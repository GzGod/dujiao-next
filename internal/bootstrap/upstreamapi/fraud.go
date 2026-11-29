package upstreamwiring

import (
	"context"

	"errors"

	"time"

	"github.com/dujiao-next/internal/app/container"
	"github.com/dujiao-next/internal/constants"
	aftersales "github.com/dujiao-next/internal/modules/procurement/application/aftersales"
	"github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
)

type fraudUpstreamRow struct {
	ID        uint                      `json:"id"`
	OrderNo   string                    `json:"order_no"`
	State     *contract.RedemptionState `json:"state,omitempty"`
	AliasCode string                    `json:"alias_code,omitempty"`
	Error     bool                      `json:"error,omitempty"`
}

func NewFraudUpstream(c *container.Container) func(context.Context, uint, string, uint) (any, error) {
	return func(ctx context.Context, orderID uint, action string, procurementID uint) (any, error) {
		if action == "upstream_refund" && procurementID == 0 {
			return nil, errors.New("procurement id is required")
		}
		ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		order, err := c.OrderService.GetOrderForAdmin(orderID)
		if err != nil {
			return nil, err
		}
		if order == nil || order.ParentID != nil || (order.RiskHoldStatus != "rejected" && order.PaidAt == nil) {
			return nil, errors.New("upstream aftersales requires a paid parent order")
		}
		if action == "upstream_pause" && procurementID == 0 && order.RiskHoldStatus != "rejected" {
			return nil, errors.New("ordinary aftersales requires a selected procurement")
		}
		ids := []uint{order.ID}
		for _, child := range order.Children {
			ids = append(ids, child.ID)
		}
		rows := make([]fraudUpstreamRow, 0)
		for _, id := range ids {
			p, err := c.ProcurementOrderRepo.GetByLocalOrderID(id)
			if err != nil {
				return nil, err
			}
			if p == nil || p.UpstreamOrderNo == "" || procurementID != 0 && p.ID != procurementID {
				continue
			}
			conn, err := c.SiteConnectionService.GetByID(p.ConnectionID)
			if err != nil {
				return nil, err
			}
			if conn == nil || conn.Protocol != constants.ConnectionProtocolGptget {
				continue
			}
			row := fraudUpstreamRow{ID: p.ID, OrderNo: p.UpstreamOrderNo}
			adapter, err := c.SiteConnectionService.GetAdapter(conn)
			if err == nil {
				if remote, ok := adapter.(aftersales.FraudRemote); ok {
					if action == "upstream_issue_alias" {
						row.State, err = aftersales.FraudOperation(ctx, remote, p.UpstreamOrderNo, "upstream_status")
						if err == nil && row.State != nil {
							_ = c.ProcurementOrderRepo.RecordReleaseBatch(p, row.State)
							batches, listErr := c.ProcurementOrderRepo.ListAvailableReleaseBatches(p.ConnectionID, 0, 50)
							if listErr != nil {
								err = listErr
							} else {
								var matched *procurementdomain.ReleaseBatch
								for i := range batches {
									if batches[i].UpstreamOrderNo == p.UpstreamOrderNo && batches[i].Generation == row.State.ReleaseGeneration {
										matched = &batches[i]
										break
									}
								}
								if matched == nil {
									err = errors.New("no available released batch for alias issuance")
								} else {
									rawCode := row.State.Code
									if rawCode == "" {
										rawCode = p.UpstreamPayload
									}
									alias, claimErr := c.ProcurementOrderRepo.ClaimReleasedBatchAlias(matched.ID, rawCode, p.LocalOrderID)
									if claimErr != nil {
										err = claimErr
									} else {
										row.AliasCode = alias.AliasCode
									}
								}
							}
						}
					} else {
						row.State, err = aftersales.FraudOperation(ctx, remote, p.UpstreamOrderNo, action)
						if err == nil && (action == "upstream_status" || action == "upstream_pause") {
							err = c.ProcurementOrderRepo.RecordReleaseBatch(p, row.State)
						}
						if err == nil && action == "upstream_refund" && row.State != nil && row.State.Financial == "refunded" {
							_ = c.ProcurementOrderRepo.MarkReleaseBatchRefunded(p.ConnectionID, p.UpstreamOrderNo)
						}
						if action == "upstream_pause" && row.State != nil {
							// Refund eligibility is verified separately on refresh.
							publicState := *row.State
							publicState.CanRefund = false
							row.State = &publicState
						}
					}
				} else {
					err = errors.New("unsupported fraud operation")
				}
			}
			row.Error = err != nil
			rows = append(rows, row)
		}
		if procurementID != 0 && (len(rows) != 1 || rows[0].Error) {
			return nil, errors.New("upstream refund could not be confirmed")
		}
		return rows, nil
	}
}
