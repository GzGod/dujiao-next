package integrationtest

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	apicredentialapp "github.com/dujiao-next/internal/modules/apicredential/application"
	apicredentialcontract "github.com/dujiao-next/internal/modules/apicredential/contract"
	apicredentialdomain "github.com/dujiao-next/internal/modules/apicredential/domain"
	apicredentialgormstore "github.com/dujiao-next/internal/modules/apicredential/infrastructure/gormstore"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupApiCredentialServiceTest(t *testing.T) (*apicredentialapp.Service, apicredentialcontract.Repository, *gorm.DB) {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&apicredentialdomain.ApiCredential{}); err != nil {
		t.Fatalf("auto migrate api credential failed: %v", err)
	}

	repo := apicredentialgormstore.New(db)
	return apicredentialapp.NewService(repo), repo, db
}

func TestApiCredentialServiceApplyCreatesPendingRecordWhenMissing(t *testing.T) {
	svc, repo, _ := setupApiCredentialServiceTest(t)

	cred, err := svc.ApplyWithReason(1001, "operate a store")
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if cred == nil {
		t.Fatal("expected credential, got nil")
	}
	if cred.Status != constants.ApiCredentialStatusPendingReview {
		t.Fatalf("expected status %s, got %s", constants.ApiCredentialStatusPendingReview, cred.Status)
	}
	if cred.UserID != 1001 {
		t.Fatalf("expected user id 1001, got %d", cred.UserID)
	}

	stored, err := repo.GetByUserID(1001)
	if err != nil {
		t.Fatalf("get by user id failed: %v", err)
	}
	if stored == nil || stored.ApplyReason != "operate a store" {
		t.Fatal("expected stored credential, got nil")
	}
}

func TestApiCredentialServiceApplyRestoresDeletedCredential(t *testing.T) {
	svc, repo, _ := setupApiCredentialServiceTest(t)
	now := time.Now()

	cred := &apicredentialdomain.ApiCredential{
		UserID:       1002,
		ApiKey:       "legacy-key",
		ApiSecret:    "legacy-secret",
		Status:       constants.ApiCredentialStatusApproved,
		RejectReason: "legacy reason",
		ApprovedAt:   &now,
		LastUsedAt:   &now,
		IsActive:     true,
	}
	if err := repo.Create(cred); err != nil {
		t.Fatalf("create credential failed: %v", err)
	}
	if err := repo.Delete(cred.ID); err != nil {
		t.Fatalf("delete credential failed: %v", err)
	}

	reapplied, err := svc.Apply(1002)
	if err != nil {
		t.Fatalf("reapply failed: %v", err)
	}
	if reapplied.ID != cred.ID {
		t.Fatalf("expected to reuse credential id %d, got %d", cred.ID, reapplied.ID)
	}
	if reapplied.Status != constants.ApiCredentialStatusPendingReview {
		t.Fatalf("expected status %s, got %s", constants.ApiCredentialStatusPendingReview, reapplied.Status)
	}
	if reapplied.ApiKey == "" || reapplied.ApiKey == "legacy-key" {
		t.Fatalf("expected new api key, got %q", reapplied.ApiKey)
	}
	if reapplied.ApiSecret != "" {
		t.Fatalf("expected api secret to be cleared, got %q", reapplied.ApiSecret)
	}
	if reapplied.RejectReason != "" {
		t.Fatalf("expected reject reason cleared, got %q", reapplied.RejectReason)
	}
	if reapplied.ApprovedAt != nil || reapplied.LastUsedAt != nil {
		t.Fatal("expected approved_at and last_used_at cleared")
	}
	if reapplied.IsActive {
		t.Fatal("expected inactive credential after reapply")
	}
	if reapplied.DeletedAt != nil {
		t.Fatal("expected deleted_at to be cleared")
	}

	stored, err := repo.GetByUserID(1002)
	if err != nil {
		t.Fatalf("get by user id failed: %v", err)
	}
	if stored == nil {
		t.Fatal("expected restored credential to be queryable")
	}
	if stored.ID != cred.ID {
		t.Fatalf("expected stored credential id %d, got %d", cred.ID, stored.ID)
	}
}

func TestApiCredentialServiceApplyResetsRejectedCredential(t *testing.T) {
	svc, repo, _ := setupApiCredentialServiceTest(t)
	now := time.Now()

	cred := &apicredentialdomain.ApiCredential{
		UserID:       1003,
		ApiKey:       "old-key",
		ApiSecret:    "old-secret",
		Status:       constants.ApiCredentialStatusRejected,
		RejectReason: "missing docs",
		ApprovedAt:   &now,
		LastUsedAt:   &now,
		IsActive:     true,
	}
	if err := repo.Create(cred); err != nil {
		t.Fatalf("create rejected credential failed: %v", err)
	}

	reapplied, err := svc.Apply(1003)
	if err != nil {
		t.Fatalf("reapply failed: %v", err)
	}
	if reapplied.ID != cred.ID {
		t.Fatalf("expected to reuse credential id %d, got %d", cred.ID, reapplied.ID)
	}
	if reapplied.Status != constants.ApiCredentialStatusPendingReview {
		t.Fatalf("expected status %s, got %s", constants.ApiCredentialStatusPendingReview, reapplied.Status)
	}
	if reapplied.ApiKey == "" || reapplied.ApiKey == "old-key" {
		t.Fatalf("expected new api key, got %q", reapplied.ApiKey)
	}
	if reapplied.ApiSecret != "" {
		t.Fatalf("expected api secret cleared, got %q", reapplied.ApiSecret)
	}
	if reapplied.RejectReason != "" {
		t.Fatalf("expected reject reason cleared, got %q", reapplied.RejectReason)
	}
	if reapplied.ApprovedAt != nil || reapplied.LastUsedAt != nil {
		t.Fatal("expected approved_at and last_used_at cleared")
	}
	if reapplied.IsActive {
		t.Fatal("expected inactive credential after reapply")
	}
}

func TestApiCredentialServiceApplyBlocksPendingReview(t *testing.T) {
	svc, repo, _ := setupApiCredentialServiceTest(t)

	cred := &apicredentialdomain.ApiCredential{
		UserID: 1004,
		Status: constants.ApiCredentialStatusPendingReview,
	}
	if err := repo.Create(cred); err != nil {
		t.Fatalf("create pending credential failed: %v", err)
	}

	_, err := svc.Apply(1004)
	if !errors.Is(err, apicredentialcontract.ErrPendingExist) {
		t.Fatalf("expected ErrPendingExist, got %v", err)
	}
}

func TestApiCredentialServiceApplyBlocksApprovedAndDisabled(t *testing.T) {
	cases := []struct {
		name   string
		userID uint
		status string
	}{
		{name: "approved", userID: 1005, status: constants.ApiCredentialStatusApproved},
		{name: "disabled", userID: 1006, status: constants.ApiCredentialStatusDisabled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo, _ := setupApiCredentialServiceTest(t)
			cred := &apicredentialdomain.ApiCredential{
				UserID: tc.userID,
				Status: tc.status,
			}
			if err := repo.Create(cred); err != nil {
				t.Fatalf("create credential failed: %v", err)
			}

			_, err := svc.Apply(tc.userID)
			if !errors.Is(err, apicredentialcontract.ErrExists) {
				t.Fatalf("expected ErrExists, got %v", err)
			}
		})
	}
}

func TestAgentProvisioningPreservesKeysAndExplicitRevocation(t *testing.T) {
	svc, repo, db := setupApiCredentialServiceTest(t)
	conn, _ := db.DB()
	conn.SetMaxOpenConns(1)
	eligible := false
	svc.AgentEligible = func(uint) (bool, error) { return eligible, nil }
	cred, err := svc.GetByUserID(9100)
	if err != nil || cred != nil {
		t.Fatal("ordinary user received credentials")
	}
	eligible = true
	cred, err = svc.GetByUserID(9100)
	if err != nil || cred == nil || !cred.IsActive || cred.Status != constants.ApiCredentialStatusApproved || cred.ApiSecret == "" {
		t.Fatal("agent was not provisioned", err)
	}
	key, secret := cred.ApiKey, cred.ApiSecret
	if err = svc.EnsureAgentAccess(9100); err != nil {
		t.Fatal(err)
	}
	cred, _ = repo.GetByUserID(9100)
	if cred.ApiKey != key || cred.ApiSecret != secret {
		t.Fatal("existing credential rotated")
	}
	if err = svc.SetActive(cred.ID, false); err != nil {
		t.Fatal(err)
	}
	cred, err = svc.GetByUserID(9100)
	if err != nil || cred.IsActive {
		t.Fatal("explicit suspension was bypassed")
	}
	pending, err := svc.Apply(9101)
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.EnsureAgentAccess(9101); err != nil {
		t.Fatal(err)
	}
	pending, _ = repo.GetByID(pending.ID)
	if pending.Status != constants.ApiCredentialStatusApproved {
		t.Fatal("pending agent still requires manual review")
	}
	if err = svc.Reject(pending.ID, "blocked"); err != nil {
		t.Fatal(err)
	}
	if err = svc.EnsureAgentAccess(9101); err != nil {
		t.Fatal(err)
	}
	pending, _ = repo.GetByID(pending.ID)
	if pending.Status != constants.ApiCredentialStatusRejected {
		t.Fatal("rejection was bypassed")
	}
}
