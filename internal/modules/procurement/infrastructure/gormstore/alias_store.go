package gormstore

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const aliasAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// GenerateAliasCode generates a 29-character uppercase alias code (XGAI-XXXX-XXXX-XXXX-XXXX-XXXX)
// matching [A-Z0-9-]{24,80} so storefront redemption pages accept it seamlessly.
func GenerateAliasCode() (string, error) {
	var b strings.Builder
	b.Grow(29)
	b.WriteString("XGAI")
	max := big.NewInt(int64(len(aliasAlphabet)))
	for group := 0; group < 5; group++ {
		b.WriteByte('-')
		for i := 0; i < 4; i++ {
			n, err := rand.Int(rand.Reader, max)
			if err != nil {
				return "", err
			}
			b.WriteByte(aliasAlphabet[n.Int64()])
		}
	}
	return b.String(), nil
}

// IssueInitialAlias idempotently creates or returns the initial alias (A1, generation=0)
// for a newly delivered procurement order.
func (s *Store) IssueInitialAlias(order *procurementdomain.Order, upstreamSKUID uint, rawCode string) (*procurementdomain.RedemptionAlias, error) {
	if order == nil || order.UpstreamOrderNo == "" || strings.TrimSpace(rawCode) == "" {
		return nil, errors.New("invalid procurement order or raw code for alias")
	}
	var existing procurementdomain.RedemptionAlias
	err := s.db.Where("connection_id = ? AND upstream_order_no = ? AND release_generation = 0", order.ConnectionID, order.UpstreamOrderNo).First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	code, err := GenerateAliasCode()
	if err != nil {
		return nil, err
	}
	alias := procurementdomain.RedemptionAlias{
		AliasCode:         code,
		ConnectionID:      order.ConnectionID,
		UpstreamOrderNo:   order.UpstreamOrderNo,
		ReleaseGeneration: 0,
		ProcurementID:     order.ID,
		UpstreamSKUID:     upstreamSKUID,
		LocalOrderID:      order.LocalOrderID,
		RawCode:           strings.TrimSpace(rawCode),
		Status:            "active",
	}
	if err := s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "connection_id"}, {Name: "upstream_order_no"}, {Name: "release_generation"}},
		DoNothing: true,
	}).Create(&alias).Error; err != nil {
		return nil, err
	}
	if alias.ID == 0 {
		if err := s.db.Where("connection_id = ? AND upstream_order_no = ? AND release_generation = 0", order.ConnectionID, order.UpstreamOrderNo).First(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	return &alias, nil
}

// ErrReleaseBatchUnavailable indicates the batch was already claimed or refunded.
var ErrReleaseBatchUnavailable = procurementcontract.ErrReleaseBatchUnavailable

// ClaimReleasedBatchAlias atomically revokes any prior active alias (A1) for the upstream order,
// issues at most one new alias (A2) for (connection_id, upstream_order_no, generation),
// and marks the release batch as claimed.
func (s *Store) ClaimReleasedBatchAlias(batchID uint, rawCode string, localOrderID uint) (*procurementdomain.RedemptionAlias, error) {
	if batchID == 0 || strings.TrimSpace(rawCode) == "" {
		return nil, errors.New("invalid batch or raw code")
	}
	code, err := GenerateAliasCode()
	if err != nil {
		return nil, err
	}
	var created *procurementdomain.RedemptionAlias
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var batch procurementdomain.ReleaseBatch
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&batch, batchID).Error; err != nil {
			return err
		}
		if batch.Status != "available" || batch.Generation < 1 {
			return ErrReleaseBatchUnavailable
		}
		now := time.Now()
		if err := tx.Model(&procurementdomain.RedemptionAlias{}).
			Where("connection_id = ? AND upstream_order_no = ? AND status = ?", batch.ConnectionID, batch.UpstreamOrderNo, "active").
			Updates(map[string]interface{}{"status": "revoked", "revoked_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		alias := procurementdomain.RedemptionAlias{
			AliasCode:         code,
			ConnectionID:      batch.ConnectionID,
			UpstreamOrderNo:   batch.UpstreamOrderNo,
			ReleaseGeneration: batch.Generation,
			ProcurementID:     batch.ProcurementID,
			UpstreamSKUID:     batch.UpstreamSKUID,
			LocalOrderID:      localOrderID,
			RawCode:           strings.TrimSpace(rawCode),
			Status:            "active",
			ReleaseReason:     batch.ReleaseReason,
		}
		if err := tx.Create(&alias).Error; err != nil {
			return err
		}
		if err := tx.Model(&batch).Updates(map[string]interface{}{"status": "claimed", "updated_at": now}).Error; err != nil {
			return err
		}
		created = &alias
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// GetAliasByCode looks up a redemption alias by its customer-facing code.
func (s *Store) GetAliasByCode(aliasCode string) (*procurementdomain.RedemptionAlias, error) {
	var alias procurementdomain.RedemptionAlias
	err := s.db.Where("alias_code = ?", strings.TrimSpace(strings.ToUpper(aliasCode))).First(&alias).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &alias, nil
}

// ListAvailableReleaseBatches returns available released batches for a connection and upstream SKU.
func (s *Store) ListAvailableReleaseBatches(connectionID, upstreamSKUID uint, limit int) ([]procurementdomain.ReleaseBatch, error) {
	if limit <= 0 {
		limit = 20
	}
	var batches []procurementdomain.ReleaseBatch
	q := s.db.Where("connection_id = ? AND status = ?", connectionID, "available")
	if upstreamSKUID > 0 {
		q = q.Where("upstream_sku_id = ?", upstreamSKUID)
	}
	if err := q.Order("id ASC").Limit(limit).Find(&batches).Error; err != nil {
		return nil, err
	}
	return batches, nil
}

// ListReleaseBatches returns recent release batches for admin visibility.
func (s *Store) ListReleaseBatches(limit int) ([]procurementdomain.ReleaseBatch, error) {
	if limit <= 0 {
		limit = 100
	}
	var batches []procurementdomain.ReleaseBatch
	if err := s.db.Order("id DESC").Limit(limit).Find(&batches).Error; err != nil {
		return nil, err
	}
	return batches, nil
}

// ListAliasesByOrderNo returns all aliases issued for an upstream order.
func (s *Store) ListAliasesByOrderNo(connectionID uint, upstreamOrderNo string) ([]procurementdomain.RedemptionAlias, error) {
	var aliases []procurementdomain.RedemptionAlias
	if err := s.db.Where("connection_id = ? AND upstream_order_no = ?", connectionID, upstreamOrderNo).Order("release_generation ASC").Find(&aliases).Error; err != nil {
		return nil, err
	}
	return aliases, nil
}

// MarkReleaseBatchRefunded marks available batches and active aliases for an upstream order as refunded.
func (s *Store) MarkReleaseBatchRefunded(connectionID uint, upstreamOrderNo string) error {
	now := time.Now()
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&procurementdomain.ReleaseBatch{}).
			Where("connection_id = ? AND upstream_order_no = ? AND status = ?", connectionID, upstreamOrderNo, "available").
			Updates(map[string]interface{}{"status": "refunded", "updated_at": now}).Error; err != nil {
			return err
		}
		return tx.Model(&procurementdomain.RedemptionAlias{}).
			Where("connection_id = ? AND upstream_order_no = ? AND status = ?", connectionID, upstreamOrderNo, "active").
			Updates(map[string]interface{}{"status": "refunded", "revoked_at": now, "updated_at": now}).Error
	})
}

// UpdateAliasStatus updates an alias status (e.g., to "consumed").
func (s *Store) UpdateAliasStatus(aliasCode, status string) error {
	return s.db.Model(&procurementdomain.RedemptionAlias{}).
		Where("alias_code = ?", aliasCode).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now()}).Error
}
