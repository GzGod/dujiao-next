package integrationtest

import (
	"context"
	"errors"
	"fmt"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"testing"
	"time"

	resellergormstore "github.com/dujiao-next/internal/modules/reseller/infrastructure/gormstore"

	resellerdomain "github.com/dujiao-next/internal/modules/reseller/domain"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

	"github.com/dujiao-next/internal/config"
	admindomain "github.com/dujiao-next/internal/modules/identity/admin/domain"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func openResellerManagementServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:reseller_management_%d?mode=memory&cache=shared", time.Now().UnixNano())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db failed: %v", err)
	}
	if err := db.AutoMigrate(&productdomain.Product{}, &userdomain.User{}, &admindomain.Admin{}, &resellerdomain.Profile{}, &resellerdomain.Domain{}, &resellerdomain.SiteConfig{}); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}
	return db
}

func seedResellerManagementUser(t *testing.T, db *gorm.DB, email string) userdomain.User {
	t.Helper()
	user := userdomain.User{Email: email, PasswordHash: "hash", DisplayName: email}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}
	return user
}

func newResellerManagementServiceForTest(db *gorm.DB) *ResellerManagementService {
	return NewResellerManagementService(resellergormstore.New(db), config.ResellerConfig{
		Enabled:          true,
		SelfApplyEnabled: true,
		SubdomainBase:    "shop.example.test",
		MainHosts:        []string{"main.example.test"},
	})
}

func TestResellerManagementApplyCreatesPendingAndReapplyRejected(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "apply-reseller@example.test")
	svc := newResellerManagementServiceForTest(db)

	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "first application"})
	if err != nil {
		t.Fatalf("ApplyUserReseller failed: %v", err)
	}
	if profile.Status != resellerdomain.ProfileStatusPendingReview || profile.ApplyReason != "first application" {
		t.Fatalf("unexpected created profile: %+v", profile)
	}

	profile.Status = resellerdomain.ProfileStatusRejected
	profile.RejectReason = "missing info"
	reviewer := uint(7)
	now := time.Now()
	profile.ReviewedBy = &reviewer
	profile.ReviewedAt = &now
	if err := db.Save(profile).Error; err != nil {
		t.Fatalf("save rejected profile failed: %v", err)
	}

	reapplied, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "second application"})
	if err != nil {
		t.Fatalf("reapply failed: %v", err)
	}
	if reapplied.Status != resellerdomain.ProfileStatusPendingReview || reapplied.ApplyReason != "second application" || reapplied.RejectReason != "" || reapplied.ReviewedBy != nil || reapplied.ReviewedAt != nil {
		t.Fatalf("unexpected reapplied profile: %+v", reapplied)
	}
}

func TestResellerManagementApplyDisabledConfigRejects(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "apply-disabled@example.test")
	svc := NewResellerManagementService(resellergormstore.New(db), config.ResellerConfig{Enabled: false, SelfApplyEnabled: true})

	_, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "want access"})
	if !errors.Is(err, ErrResellerApplyDisabled) {
		t.Fatalf("expected ErrResellerApplyDisabled, got %v", err)
	}
}

func TestResellerManagementApproveActivatesProfileWithoutAutoSubdomain(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "approve-reseller@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "approve me"})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}

	approved, err := svc.ApproveProfile(context.Background(), 9, profile.ID, ResellerApproveInput{
		DefaultMarkupPercent: decimal.NewFromInt(12),
		MaxMarkupPercent:     decimal.NewFromInt(45),
	})
	if err != nil {
		t.Fatalf("ApproveProfile failed: %v", err)
	}
	if approved.Profile.Status != resellerdomain.ProfileStatusActive || approved.Profile.ReviewedBy == nil || *approved.Profile.ReviewedBy != 9 {
		t.Fatalf("unexpected approved profile: %+v", approved.Profile)
	}
	if approved.SystemDomain != nil {
		t.Fatalf("expected approval to skip automatic system domain, got %+v", approved.SystemDomain)
	}
	var count int64
	if err := db.Model(&resellerdomain.Domain{}).Where("reseller_id = ?", profile.ID).Count(&count).Error; err != nil {
		t.Fatalf("count domains failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected no domains after approval, got %d", count)
	}
}

func TestResellerManagementRejectsDefaultMarkupAboveMaxMarkup(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "markup-limit@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "approve me"})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}

	_, err = svc.ApproveProfile(context.Background(), 9, profile.ID, ResellerApproveInput{
		DefaultMarkupPercent: decimal.NewFromInt(30),
		MaxMarkupPercent:     decimal.NewFromInt(10),
	})
	if !errors.Is(err, ErrResellerProfileStatusInvalid) {
		t.Fatalf("expected ErrResellerProfileStatusInvalid on approve, got %v", err)
	}

	approved, err := svc.ApproveProfile(context.Background(), 9, profile.ID, ResellerApproveInput{
		DefaultMarkupPercent: decimal.NewFromInt(10),
		MaxMarkupPercent:     decimal.NewFromInt(30),
	})
	if err != nil {
		t.Fatalf("approve valid profile failed: %v", err)
	}
	_, err = svc.UpdateProfileOperationalConfig(9, approved.Profile.ID, ResellerProfileUpdateInput{
		DefaultMarkupPercent: decimal.NewFromInt(40),
		MaxMarkupPercent:     decimal.NewFromInt(30),
		SettlementStatus:     resellerdomain.SettlementStatusNormal,
	})
	if !errors.Is(err, ErrResellerProfileStatusInvalid) {
		t.Fatalf("expected ErrResellerProfileStatusInvalid on update, got %v", err)
	}
}

func TestResellerManagementAssignSystemSubdomainCreatesAndEditsReadableDomain(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "assign-subdomain@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "approve me"})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if _, err := svc.ApproveProfile(context.Background(), 9, profile.ID, ResellerApproveInput{}); err != nil {
		t.Fatalf("approve profile failed: %v", err)
	}

	created, err := svc.AssignSystemSubdomain(context.Background(), 9, profile.ID, ResellerSystemDomainInput{Subdomain: "Hello"})
	if err != nil {
		t.Fatalf("AssignSystemSubdomain create failed: %v", err)
	}
	if created.Domain != "hello.shop.example.test" || created.Type != resellerdomain.DomainTypeSubdomain || created.Status != resellerdomain.DomainStatusActive || created.VerificationStatus != resellerdomain.DomainVerificationVerified || !created.IsPrimary || created.VerifiedAt == nil {
		t.Fatalf("unexpected created system domain: %+v", created)
	}

	updated, err := svc.AssignSystemSubdomain(context.Background(), 9, profile.ID, ResellerSystemDomainInput{Subdomain: "brand.shop.example.test"})
	if err != nil {
		t.Fatalf("AssignSystemSubdomain update failed: %v", err)
	}
	if updated.ID != created.ID || updated.Domain != "brand.shop.example.test" || !updated.IsPrimary {
		t.Fatalf("unexpected updated system domain: created=%+v updated=%+v", created, updated)
	}
	var domains []resellerdomain.Domain
	if err := db.Where("reseller_id = ? AND type = ?", profile.ID, resellerdomain.DomainTypeSubdomain).Find(&domains).Error; err != nil {
		t.Fatalf("list system domains failed: %v", err)
	}
	if len(domains) != 1 {
		t.Fatalf("expected one editable system domain, got %+v", domains)
	}
}

func TestResellerManagementSubmitCustomDomainRequiresActiveProfile(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "custom-domain@example.test")
	svc := newResellerManagementServiceForTest(db)
	if _, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "pending"}); err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	_, err := svc.SubmitUserCustomDomain(user.ID, "shop.customer.example")
	if !errors.Is(err, ErrResellerProfileInactive) {
		t.Fatalf("expected ErrResellerProfileInactive, got %v", err)
	}
}

func TestResellerManagementSubmitAndApproveCustomDomain(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "domain-approve@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "approve me"})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if _, err := svc.ApproveProfile(context.Background(), 9, profile.ID, ResellerApproveInput{}); err != nil {
		t.Fatalf("approve profile failed: %v", err)
	}

	domain, err := svc.SubmitUserCustomDomain(user.ID, "Shop.Customer.Example:443")
	if err != nil {
		t.Fatalf("SubmitUserCustomDomain failed: %v", err)
	}
	if domain.Domain != "shop.customer.example" || domain.Type != resellerdomain.DomainTypeCustom || domain.VerificationStatus != resellerdomain.DomainVerificationPending || domain.Status != resellerdomain.DomainStatusPendingReview || domain.VerificationToken != "" {
		t.Fatalf("unexpected submitted domain: %+v", domain)
	}

	approved, err := svc.ApproveDomain(context.Background(), 9, domain.ID)
	if err != nil {
		t.Fatalf("ApproveDomain failed: %v", err)
	}
	if approved.Status != resellerdomain.DomainStatusActive || approved.VerificationStatus != resellerdomain.DomainVerificationVerified || approved.VerifiedAt == nil {
		t.Fatalf("unexpected approved domain: %+v", approved)
	}
}

func TestResellerManagementDisablePrimaryDomainPromotesNextActiveVerifiedDomain(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "disable-primary@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Reason: "approve me"})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	approved, err := svc.ApproveProfile(context.Background(), 9, profile.ID, ResellerApproveInput{})
	if err != nil {
		t.Fatalf("approve profile failed: %v", err)
	}
	now := time.Now()
	primary := resellerdomain.Domain{
		ResellerID:         approved.Profile.ID,
		Domain:             "primary.shop.example.test",
		Type:               resellerdomain.DomainTypeSubdomain,
		Status:             resellerdomain.DomainStatusActive,
		VerificationStatus: resellerdomain.DomainVerificationVerified,
		IsPrimary:          true,
		VerifiedAt:         &now,
	}
	secondary := resellerdomain.Domain{
		ResellerID:         approved.Profile.ID,
		Domain:             "secondary.shop.example.test",
		Type:               resellerdomain.DomainTypeSubdomain,
		Status:             resellerdomain.DomainStatusActive,
		VerificationStatus: resellerdomain.DomainVerificationVerified,
		IsPrimary:          false,
		VerifiedAt:         &now,
	}
	if err := db.Create(&primary).Error; err != nil {
		t.Fatalf("create primary domain failed: %v", err)
	}
	if err := db.Create(&secondary).Error; err != nil {
		t.Fatalf("create secondary domain failed: %v", err)
	}

	disabled, err := svc.DisableDomain(context.Background(), 9, primary.ID)
	if err != nil {
		t.Fatalf("disable primary domain failed: %v", err)
	}
	if disabled.IsPrimary {
		t.Fatalf("disabled domain should not remain primary: %+v", disabled)
	}
	var loadedSecondary resellerdomain.Domain
	if err := db.First(&loadedSecondary, secondary.ID).Error; err != nil {
		t.Fatalf("load secondary domain failed: %v", err)
	}
	if !loadedSecondary.IsPrimary {
		t.Fatalf("expected active verified secondary domain to become primary: %+v", loadedSecondary)
	}
}

func TestNewResellerDefaultsToChatGPTOnly(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	for _, slug := range []string{"gpt-plus-top-up", "claude-pro-us", "us-ip"} {
		p := productdomain.Product{Slug: slug, TitleJSON: jsonmap.JSON{"zh-CN": slug}}
		if err := db.Create(&p).Error; err != nil {
			t.Fatal(err)
		}
	}
	user := seedResellerManagementUser(t, db, "scope@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{})
	if err != nil {
		t.Fatal(err)
	}
	profile.SupplyPricing = &resellerdomain.SupplyPricing{}
	if err := db.Save(profile).Error; err != nil {
		t.Fatal(err)
	}
	result, err := svc.ApproveProfile(context.Background(), 1, profile.ID, ResellerApproveInput{DefaultMarkupPercent: decimal.Zero, MaxMarkupPercent: decimal.NewFromInt(50)})
	if err != nil {
		t.Fatal(err)
	}
	var products []productdomain.Product
	db.Find(&products)
	for _, p := range products {
		if result.Profile.CanSupplyProduct(p.ID) != (p.Slug == "gpt-plus-top-up") {
			t.Fatalf("incorrect supply access for %s", p.Slug)
		}
	}
	legacy := &resellerdomain.Profile{}
	for _, p := range products {
		if !legacy.CanSupplyProduct(p.ID) {
			t.Fatal("legacy site changed")
		}
	}
}

func TestDomainDNSInstructionsPersistWithoutApproving(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "dns-owner@example.test")
	svc := newResellerManagementServiceForTest(db)
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{})
	if err != nil {
		t.Fatal(err)
	}
	profile.Status = resellerdomain.ProfileStatusActive
	if err := db.Save(profile).Error; err != nil {
		t.Fatal(err)
	}
	row := resellerdomain.Domain{ResellerID: profile.ID, Domain: "shop.customer.example", Type: resellerdomain.DomainTypeCustom, Status: resellerdomain.DomainStatusPendingReview, VerificationStatus: resellerdomain.DomainVerificationPending}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	input := resellerdomain.DomainDNS{CNAME: "target.up.railway.app", RecordName: "shop", TXTHost: "_railway-verify.shop", TXTValue: "railway-verify=test", Status: "pending_dns"}
	updated, err := svc.UpdateDomainDNS(1, row.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if updated.DNS == nil || updated.DNS.CNAME != input.CNAME || updated.DNS.UpdatedAt.IsZero() || updated.Status != resellerdomain.DomainStatusPendingReview || updated.VerificationStatus != resellerdomain.DomainVerificationPending {
		t.Fatalf("invalid DNS configuration: %+v", updated)
	}
	for _, invalid := range []resellerdomain.DomainDNS{{CNAME: "https://wrong.example", Status: "pending_dns"}, {CNAME: "ok.example", Status: "unknown"}, {CNAME: "ok.example", TXTHost: "_verify", Status: "pending_dns"}} {
		if _, err := svc.UpdateDomainDNS(1, row.ID, invalid); err == nil {
			t.Fatal("accepted invalid DNS input")
		}
	}
}

func TestOriginDomainInstructionsOnSubmission(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	user := seedResellerManagementUser(t, db, "origin@example.test")
	profile := resellerdomain.Profile{UserID: user.ID, Status: resellerdomain.ProfileStatusActive}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewResellerManagementService(resellergormstore.New(db), config.ResellerConfig{Enabled: true, OriginIPv4: "192.0.2.1"})
	seen := map[string]bool{}
	for host, label := range map[string]string{"example.org": "@", "store.example.co.uk": "store"} {
		row, err := svc.SubmitUserCustomDomain(user.ID, host)
		if err != nil {
			t.Fatal(err)
		}
		if row.DNS == nil || row.DNS.A != "192.0.2.1" || row.DNS.RecordName != label || len(row.DNS.TXTValue) != 48 || seen[row.DNS.TXTValue] {
			t.Fatalf("incorrect records for %s", host)
		}
		seen[row.DNS.TXTValue] = true
		if _, err := svc.ApproveDomain(context.Background(), 1, row.ID); err == nil {
			t.Fatal("approved without ownership proof")
		}
	}
}

func TestApprovalBindsSubmittedDomainAtomically(t *testing.T) {
	db := openResellerManagementServiceTestDB(t)
	repo := resellergormstore.New(db)
	svc := NewResellerManagementService(repo, config.ResellerConfig{Enabled: true, SelfApplyEnabled: true, OriginIPv4: "192.0.2.1"})
	user := seedResellerManagementUser(t, db, "onboarding@example.test")
	if _, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{}); err == nil {
		t.Fatal("missing domain accepted")
	}
	profile, err := svc.ApplyUserReseller(user.ID, ResellerApplyInput{Domain: "Shop.Example.org"})
	if err != nil {
		t.Fatal(err)
	}
	if profile.ApplyDomain != "shop.example.org" {
		t.Fatal("domain missing from application")
	}
	other := seedResellerManagementUser(t, db, "other-onboarding@example.test")
	otherProfile, err := svc.ApplyUserReseller(other.ID, ResellerApplyInput{Domain: "shop.example.org"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ApproveProfile(context.Background(), 1, profile.ID, ResellerApproveInput{}); err != nil {
		t.Fatal(err)
	}
	domains, err := repo.ListDomainsByResellerID(profile.ID)
	if err != nil || len(domains) != 1 || domains[0].DNS == nil || domains[0].DNS.A != "192.0.2.1" || domains[0].DNS.TXTValue == "" || domains[0].Status != resellerdomain.DomainStatusPendingReview {
		t.Fatal("approval did not prepare DNS instructions", err)
	}
	if _, err = svc.ApproveProfile(context.Background(), 1, otherProfile.ID, ResellerApproveInput{}); err == nil {
		t.Fatal("duplicate binding accepted")
	}
	pending, err := repo.GetProfileByID(otherProfile.ID)
	if err != nil || pending.Status != resellerdomain.ProfileStatusPendingReview {
		t.Fatal("failed binding did not roll back approval")
	}
}
