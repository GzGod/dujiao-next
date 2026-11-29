package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/dujiao-next/internal/modules/procurement/infrastructure/gormstore"
)

type redemptionAliasStore interface {
	IssueInitialAlias(order *procurementdomain.Order, upstreamSKUID uint, rawCode string) (*procurementdomain.RedemptionAlias, error)
	ClaimReleasedBatchAlias(batchID uint, rawCode string, localOrderID uint) (*procurementdomain.RedemptionAlias, error)
	ListAvailableReleaseBatches(connectionID, upstreamSKUID uint, limit int) ([]procurementdomain.ReleaseBatch, error)
}

type redemptionPilotConnection interface {
	Protocol() string
	InspectRedemption(ctx context.Context, orderNo string) (*procurementcontract.RedemptionState, error)
	HasRedemptionOperation(ctx context.Context, operation string) (bool, error)
}

// tryReuseReleasedBatch checks if there is an available released batch for the same
// (connection_id, upstream_sku_id), re-verifies live with upstream that release_status == "released",
// atomically revokes A1 and issues A2, and fulfills the local order without a new upstream purchase.
func (s *Service) tryReuseReleasedBatch(
	ctx context.Context,
	procOrder *procurementdomain.Order,
	localOrder *procurementdomain.LocalOrder,
	connection procurementcontract.UpstreamConnection,
	upstreamSKUID uint,
) (bool, error) {
	aliasStore, ok := s.procRepo.(redemptionAliasStore)
	if !ok {
		return false, nil
	}
	pilotConn, ok := connection.(redemptionPilotConnection)
	if !ok || pilotConn.Protocol() != constants.ConnectionProtocolGptget {
		return false, nil
	}
	batches, err := aliasStore.ListAvailableReleaseBatches(procOrder.ConnectionID, upstreamSKUID, 10)
	if err != nil || len(batches) == 0 {
		return false, nil
	}
	hasInventory, err := pilotConn.HasRedemptionOperation(ctx, "released_inventory")
	if err != nil || !hasInventory {
		return false, nil
	}
	hasRetry, err := pilotConn.HasRedemptionOperation(ctx, "retry_original_code")
	if err != nil || !hasRetry {
		return false, nil
	}

	for _, batch := range batches {
		state, err := pilotConn.InspectRedemption(ctx, batch.UpstreamOrderNo)
		if err != nil || state == nil {
			continue
		}
		if !state.CodeValid || state.ReleaseStatus != "released" || state.ReleaseMode == "refund_only" ||
			state.ReleaseGeneration != batch.Generation || state.RedemptionVersion < 1 || state.Financial != "paid" {
			continue
		}
		rawCode := strings.TrimSpace(state.Code)
		if rawCode == "" {
			origProc, origErr := s.procRepo.GetByID(batch.ProcurementID)
			if origErr == nil && origProc != nil {
				rawCode = strings.TrimSpace(origProc.UpstreamPayload)
			}
		}
		if rawCode == "" {
			continue
		}
		alias, err := aliasStore.ClaimReleasedBatchAlias(batch.ID, rawCode, localOrder.ID)
		if err != nil {
			if errors.Is(err, gormstore.ErrReleaseBatchUnavailable) {
				continue
			}
			logger.Warnw("procurement_reuse_claim_failed",
				"procurement_order_id", procOrder.ID,
				"batch_id", batch.ID,
				"error", err,
			)
			continue
		}

		now := time.Now()
		fulfillment := &procurementcontract.Fulfillment{
			Type:        "auto",
			Status:      "delivered",
			Payload:     alias.AliasCode,
			DeliveredAt: &now,
		}
		if s.orderLifecycle != nil {
			if err := s.createUpstreamFulfillment(procOrder.LocalOrderID, fulfillment, now); err != nil {
				logger.Warnw("procurement_reuse_fulfillment_failed",
					"procurement_order_id", procOrder.ID,
					"alias_code", alias.AliasCode,
					"error", err,
				)
				return false, err
			}
		}

		updates := map[string]interface{}{
			"upstream_order_no": batch.UpstreamOrderNo,
			"upstream_amount":   "0",
			"upstream_currency": "CNY",
			"upstream_payload":  alias.AliasCode,
			"error_message":     "",
			"retry_count":       0,
			"updated_at":        now,
		}
		fulfilled, err := s.procRepo.UpdateStatus(procOrder.ID, procOrder.Status, constants.ProcurementStatusFulfilled, updates)
		if err != nil {
			return false, err
		}
		if !fulfilled {
			return true, nil
		}

		_ = s.orderRepo.UpdateStatus(procOrder.LocalOrderID, constants.OrderStatusDelivered, map[string]interface{}{
			"updated_at": now,
		})
		if localOrder.ParentID != nil && s.orderLifecycle != nil {
			if status, syncErr := s.orderLifecycle.SyncParentStatus(*localOrder.ParentID, now); syncErr == nil {
				if status == "" {
					status = constants.OrderStatusDelivered
				}
				if status != constants.OrderStatusCanceled {
					_, _ = s.orderLifecycle.EnqueueStatusEmail(*localOrder.ParentID, status)
				}
			}
		} else if s.orderLifecycle != nil {
			_, _ = s.orderLifecycle.EnqueueStatusEmail(localOrder.ID, constants.OrderStatusDelivered)
		}

		logger.Infow("procurement_reused_released_batch",
			"procurement_order_id", procOrder.ID,
			"local_order_id", localOrder.ID,
			"upstream_order_no", batch.UpstreamOrderNo,
			"release_generation", batch.Generation,
			"alias_code", alias.AliasCode,
		)
		return true, nil
	}
	return false, nil
}

// wrapInitialAliasFulfillment issues an initial alias (A1, generation=0) for gptget
// procurement orders so the customer never sees the raw platform code A.
func (s *Service) wrapInitialAliasFulfillment(
	procOrder *procurementdomain.Order,
	localOrder *procurementdomain.LocalOrder,
	fulfillment *procurementcontract.Fulfillment,
) *procurementcontract.Fulfillment {
	if fulfillment == nil || strings.TrimSpace(fulfillment.Payload) == "" || procOrder.UpstreamOrderNo == "" {
		return fulfillment
	}
	aliasStore, ok := s.procRepo.(redemptionAliasStore)
	if !ok {
		return fulfillment
	}
	conn, err := s.connections.Open(procOrder.ConnectionID)
	if err != nil || conn == nil {
		return fulfillment
	}
	pilotConn, ok := conn.(redemptionPilotConnection)
	if !ok || pilotConn.Protocol() != constants.ConnectionProtocolGptget {
		return fulfillment
	}
	var upstreamSKUID uint
	if localOrder != nil && len(localOrder.Items) > 0 && s.skuMapRepo != nil {
		if skuID, _, _, found, err := s.skuMapRepo.FindUpstreamSKUInfo(localOrder.Items[0].SKUID); err == nil && found {
			upstreamSKUID = skuID
		}
	}
	alias, err := aliasStore.IssueInitialAlias(procOrder, upstreamSKUID, fulfillment.Payload)
	if err != nil {
		logger.Warnw("procurement_issue_initial_alias_failed",
			"procurement_order_id", procOrder.ID,
			"upstream_order_no", procOrder.UpstreamOrderNo,
			"error", err,
		)
		return fulfillment
	}
	copied := *fulfillment
	copied.Payload = alias.AliasCode
	return &copied
}
