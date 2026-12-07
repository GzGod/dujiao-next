package gormstore

import (
	"errors"
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"
	procurementcontract "github.com/dujiao-next/internal/modules/procurement/contract"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestChildDeliveryAfterParentLock(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&lifecycleOrderRecord{}, &lifecycleFulfillmentRecord{}); err != nil {
		t.Fatal(err)
	}
	parentID := uint(41)
	for _, o := range []lifecycleOrderRecord{{ID: 41, RiskHoldStatus: "pending_review"}, {ID: 42, ParentID: &parentID}} {
		if err := db.Create(&o).Error; err != nil {
			t.Fatal(err)
		}
	}
	l := NewLifecycle(db, nil, nil, config.EmailConfig{})
	f := &procurementcontract.Fulfillment{Payload: "test-only"}
	now := time.Now()
	if err := l.CreateUpstreamFulfillment(42, f, now); !errors.Is(err, procurementcontract.ErrOrderRiskHeld) {
		t.Fatalf("held parent: %v", err)
	}
	var count int64
	if err := db.Model(&lifecycleFulfillmentRecord{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("held delivery count=%d err=%v", count, err)
	}
	if err := db.Model(&lifecycleOrderRecord{}).Where("id = ?", 41).Update("risk_hold_status", "released").Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := l.CreateUpstreamFulfillment(42, f, now); err != nil {
			t.Fatal(err)
		}
	}
	var records []lifecycleFulfillmentRecord
	if err := db.Find(&records).Error; err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].OrderID != 42 || records[0].Payload != f.Payload || records[0].Status != "delivered" {
		t.Fatal("expected exactly one child fulfillment with original payload")
	}
}

func TestCompletedProgressSurvivesDelayedCheckAndCodeReplacement(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("CREATE TABLE procurement_orders(id INTEGER PRIMARY KEY, observed_progress TEXT, code_revision INTEGER, upstream_order_no TEXT, deleted_at DATETIME, status TEXT)").Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("INSERT INTO procurement_orders VALUES(1,NULL,1,'fixture',NULL,'fulfilled')").Error; err != nil {
		t.Fatal(err)
	}
	store := New(db)
	original := procurementdomain.Order{ID: 1, CodeRevision: 1, UpstreamOrderNo: "fixture"}
	observe := func(progress string) {
		t.Helper()
		if err := store.ObserveRedemptionProgress(t.Context(), &original, "", progress); err != nil {
			t.Fatal(err)
		}
	}
	assertState := func(want string) {
		t.Helper()
		var got string
		if err := db.Raw("SELECT observed_progress FROM procurement_orders WHERE id=1").Scan(&got).Error; err != nil || got != want {
			t.Fatalf("got %q want %q err=%v", got, want, err)
		}
	}
	observe("completed")
	observe("processing")
	assertState("completed")
	if err := db.Exec("UPDATE procurement_orders SET code_revision=2,observed_progress='unused' WHERE id=1").Error; err != nil {
		t.Fatal(err)
	}
	observe("completed")
	assertState("unused")
}
