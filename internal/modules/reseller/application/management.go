package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"golang.org/x/net/publicsuffix"
	"net/netip"
	"regexp"
	"strings"
	"time"

	resellercontract "github.com/dujiao-next/internal/modules/reseller/contract"

	resellerdomain "github.com/dujiao-next/internal/modules/reseller/domain"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

type ManagementService struct {
	EnqueueApprovalEmail func(profileID uint, reviewedAt time.Time) error
	store                resellercontract.ManagementStore
	cfg                  config.ResellerConfig
}

type ResellerApplyInput struct {
	Domain string
	Reason string
}

type ResellerApproveInput struct {
	DefaultMarkupPercent decimal.Decimal
	MaxMarkupPercent     decimal.Decimal
}

type ResellerProfileUpdateInput struct {
	SupplyPricing        *resellerdomain.SupplyPricing
	DefaultMarkupPercent decimal.Decimal
	MaxMarkupPercent     decimal.Decimal
	SettlementStatus     string
	Reason               string
}

type ResellerSystemDomainInput struct {
	Subdomain string
}

type ResellerApproveResult struct {
	Profile      *resellerdomain.Profile
	SystemDomain *resellerdomain.Domain
}

func NewManagementService(store resellercontract.ManagementStore, cfg config.ResellerConfig) *ManagementService {
	return &ManagementService{store: store, cfg: cfg}
}

func (s *ManagementService) GetUserManagementSnapshot(userID uint) (*resellerdomain.Profile, []resellerdomain.Domain, bool, error) {
	if s == nil || s.store == nil || userID == 0 {
		return nil, []resellerdomain.Domain{}, false, nil
	}
	profile, err := s.store.GetProfileByUserID(userID)
	if err != nil {
		return nil, nil, false, err
	}
	if profile == nil {
		return nil, []resellerdomain.Domain{}, s.cfg.Enabled && s.cfg.SelfApplyEnabled, nil
	}
	domains, err := s.store.ListDomainsByResellerID(profile.ID)
	if err != nil {
		return nil, nil, false, err
	}
	canApply := profile.Status == resellerdomain.ProfileStatusRejected && s.cfg.Enabled && s.cfg.SelfApplyEnabled
	return profile, domains, canApply, nil
}

func (s *ManagementService) ApplyUserReseller(userID uint, input ResellerApplyInput) (*resellerdomain.Profile, error) {
	if s == nil || s.store == nil || userID == 0 {
		return nil, productcontract.ErrNotFound
	}
	if !s.cfg.Enabled || !s.cfg.SelfApplyEnabled {
		return nil, resellercontract.ErrApplyDisabled
	}
	var host string
	if input.Domain != "" || s.cfg.OriginIPv4 != "" {
		var err error
		host, err = normalizeAndValidateCustomDomain(input.Domain, s.cfg)
		if err != nil {
			return nil, err
		}
		if !validApplicationHost(host) || strings.Contains(input.Domain, ":") {
			return nil, resellercontract.ErrDomainInvalid
		}
		bound, err := s.store.FindDomainByHost(host)
		if err != nil {
			return nil, err
		}
		if bound != nil && (bound.Profile == nil || bound.Profile.UserID != userID) {
			return nil, resellercontract.ErrDomainConflict
		}
	}
	reason := strings.TrimSpace(input.Reason)
	existing, err := s.store.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		profile := &resellerdomain.Profile{
			UserID:      userID,
			Status:      resellerdomain.ProfileStatusPendingReview,
			ApplyReason: reason, ApplyDomain: host,
			SettlementStatus: resellerdomain.SettlementStatusNormal,
		}
		if err := s.store.CreateProfile(profile); err != nil {
			return nil, err
		}
		return s.store.GetProfileByID(profile.ID)
	}
	switch existing.Status {
	case resellerdomain.ProfileStatusRejected:
		existing.Status = resellerdomain.ProfileStatusPendingReview
		existing.ApplyReason = reason
		existing.ApplyDomain = host
		existing.RejectReason = ""
		existing.ReviewedBy = nil
		existing.ReviewedAt = nil
		if err := s.store.UpdateProfile(existing); err != nil {
			return nil, err
		}
		return s.store.GetProfileByID(existing.ID)
	case resellerdomain.ProfileStatusPendingReview, resellerdomain.ProfileStatusActive:
		return existing, nil
	case resellerdomain.ProfileStatusDisabled:
		return nil, resellercontract.ErrProfileInactive
	default:
		return nil, resellercontract.ErrProfileStatusInvalid
	}
}

func (s *ManagementService) ApproveProfile(ctx context.Context, adminID, profileID uint, input ResellerApproveInput) (*ResellerApproveResult, error) {
	if s == nil || s.store == nil || adminID == 0 || profileID == 0 {
		return nil, productcontract.ErrNotFound
	}
	if err := validateResellerProfileMarkup(input.DefaultMarkupPercent, input.MaxMarkupPercent); err != nil {
		return nil, err
	}
	var result *ResellerApproveResult
	err := s.store.WithinManagementTransaction(func(repoTx resellercontract.ManagementStore) error {
		profile, err := repoTx.GetProfileByID(profileID)
		if err != nil {
			return err
		}
		if profile == nil {
			return productcontract.ErrNotFound
		}
		if profile.Status != resellerdomain.ProfileStatusPendingReview && profile.Status != resellerdomain.ProfileStatusRejected {
			return resellercontract.ErrProfileStatusInvalid
		}
		// Existing active sites are untouched. Only first approval with no
		// administrator-specified scope receives the ChatGPT allowlist.
		if profile.SupplyPricing == nil || profile.SupplyPricing.AllowedProductIDs == nil {
			ids, err := repoTx.DefaultChatGPTProductIDs()
			if err != nil {
				return err
			}
			if profile.SupplyPricing == nil {
				profile.SupplyPricing = &resellerdomain.SupplyPricing{}
			}
			profile.SupplyPricing.AllowedProductIDs = &ids
		}
		if profile.SupplyPricing.DefaultMarkupPercent == nil {
			percent := "1"
			profile.SupplyPricing.DefaultMarkupPercent = &percent
		}
		now := time.Now()
		if profile.SupplyPricing.Grade == "" {
			profile.SupplyPricing.Grade = "basic"
		}
		profile.Status = resellerdomain.ProfileStatusActive
		profile.RejectReason = ""
		profile.DefaultMarkupPercent = money.FromDecimal(input.DefaultMarkupPercent)
		profile.MaxMarkupPercent = money.FromDecimal(input.MaxMarkupPercent)
		profile.SettlementStatus = resellerdomain.SettlementStatusNormal
		profile.ReviewedBy = &adminID
		profile.ReviewedAt = &now
		if err := repoTx.UpdateProfile(profile); err != nil {
			return err
		}
		if profile.ApplyDomain != "" {
			if _, err := s.createCustomDomain(repoTx, profile.ID, profile.ApplyDomain); err != nil {
				return err
			}
		}
		result = &ResellerApproveResult{Profile: profile}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result != nil && result.Profile != nil && result.Profile.ReviewedAt != nil && s.EnqueueApprovalEmail != nil {
		if err := s.EnqueueApprovalEmail(result.Profile.ID, *result.Profile.ReviewedAt); err != nil {
			logger.Warnw("reseller_approval_email_enqueue_failed", "profile_id", result.Profile.ID, "error", err)
		}
	}
	if result != nil && result.SystemDomain != nil {
		_ = cache.DelResellerDomain(ctx, result.SystemDomain.Domain)
	}
	return result, nil
}

func (s *ManagementService) AssignSystemSubdomain(ctx context.Context, adminID, profileID uint, input ResellerSystemDomainInput) (*resellerdomain.Domain, error) {
	if s == nil || s.store == nil || adminID == 0 || profileID == 0 {
		return nil, productcontract.ErrNotFound
	}
	base := resellercontract.NormalizeHost(s.cfg.SubdomainBase)
	if base == "" {
		return nil, resellercontract.ErrSubdomainBaseMissing
	}
	nextDomain, err := normalizeAndValidateSystemSubdomain(input.Subdomain, base, s.cfg)
	if err != nil {
		return nil, err
	}
	cacheDomains := make([]string, 0, 3)
	var updatedID uint
	err = s.store.WithinManagementTransaction(func(repoTx resellercontract.ManagementStore) error {
		profile, err := repoTx.GetProfileByID(profileID)
		if err != nil {
			return err
		}
		if profile == nil {
			return productcontract.ErrNotFound
		}
		existingHost, err := repoTx.FindDomainByHost(nextDomain)
		if err != nil {
			return err
		}
		domains, err := repoTx.ListDomainsByResellerID(profile.ID)
		if err != nil {
			return err
		}
		var systemDomain *resellerdomain.Domain
		hasPrimary := false
		for i := range domains {
			domain := domains[i]
			if domain.IsPrimary {
				hasPrimary = true
			}
			if domain.Type == resellerdomain.DomainTypeSubdomain && systemDomain == nil {
				copyDomain := domain
				systemDomain = &copyDomain
			}
		}
		if existingHost != nil && existingHost.ResellerID != profile.ID {
			return resellercontract.ErrDomainConflict
		}
		if existingHost != nil && systemDomain != nil && existingHost.ID != systemDomain.ID {
			return resellercontract.ErrDomainConflict
		}
		now := time.Now()
		shouldBePrimary := !hasPrimary || (systemDomain != nil && systemDomain.IsPrimary)
		if systemDomain == nil {
			row, err := repoTx.UpsertDomain(resellerdomain.Domain{
				ResellerID:         profile.ID,
				Domain:             nextDomain,
				Type:               resellerdomain.DomainTypeSubdomain,
				VerificationStatus: resellerdomain.DomainVerificationVerified,
				Status:             resellerdomain.DomainStatusActive,
				IsPrimary:          shouldBePrimary,
				VerifiedAt:         &now,
			})
			if err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "already exists") ||
					strings.Contains(strings.ToLower(err.Error()), "unique") ||
					strings.Contains(strings.ToLower(err.Error()), "duplicate") {
					return resellercontract.ErrDomainConflict
				}
				return err
			}
			updatedID = row.ID
			cacheDomains = append(cacheDomains, row.Domain)
			return nil
		}
		if systemDomain.Domain != "" {
			cacheDomains = append(cacheDomains, systemDomain.Domain)
		}
		systemDomain.Domain = nextDomain
		systemDomain.Type = resellerdomain.DomainTypeSubdomain
		systemDomain.VerificationToken = ""
		systemDomain.VerificationStatus = resellerdomain.DomainVerificationVerified
		systemDomain.Status = resellerdomain.DomainStatusActive
		systemDomain.IsPrimary = shouldBePrimary
		systemDomain.VerifiedAt = &now
		if err := repoTx.UpdateDomain(systemDomain); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "already exists") ||
				strings.Contains(strings.ToLower(err.Error()), "unique") ||
				strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				return resellercontract.ErrDomainConflict
			}
			return err
		}
		updatedID = systemDomain.ID
		cacheDomains = append(cacheDomains, systemDomain.Domain)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, domain := range cacheDomains {
		if domain != "" {
			_ = cache.DelResellerDomain(ctx, domain)
		}
	}
	return s.store.GetDomainByID(updatedID)
}

func (s *ManagementService) RejectProfile(adminID, profileID uint, reason string) (*resellerdomain.Profile, error) {
	return s.updateProfileReviewStatus(adminID, profileID, resellerdomain.ProfileStatusRejected, strings.TrimSpace(reason))
}

func (s *ManagementService) DisableProfile(adminID, profileID uint, reason string) (*resellerdomain.Profile, error) {
	return s.updateProfileReviewStatus(adminID, profileID, resellerdomain.ProfileStatusDisabled, strings.TrimSpace(reason))
}

func (s *ManagementService) RestoreProfile(adminID, profileID uint) (*resellerdomain.Profile, error) {
	return s.updateProfileReviewStatus(adminID, profileID, resellerdomain.ProfileStatusActive, "")
}

func (s *ManagementService) UpdateProfileOperationalConfig(adminID, profileID uint, input ResellerProfileUpdateInput) (*resellerdomain.Profile, error) {
	if s == nil || s.store == nil || adminID == 0 || profileID == 0 {
		return nil, productcontract.ErrNotFound
	}
	if err := validateResellerProfileMarkup(input.DefaultMarkupPercent, input.MaxMarkupPercent); err != nil {
		return nil, err
	}
	settlementStatus := strings.TrimSpace(input.SettlementStatus)
	if settlementStatus != "" && settlementStatus != resellerdomain.SettlementStatusNormal && settlementStatus != resellerdomain.SettlementStatusFrozen {
		return nil, resellercontract.ErrProfileStatusInvalid
	}
	if err := validateSupplyPricing(input.SupplyPricing); err != nil {
		return nil, err
	}
	if input.SupplyPricing != nil {
		candidate := &resellerdomain.Profile{SupplyPricing: input.SupplyPricing}
		for _, productID := range input.SupplyPricing.BlockedProductIDs {
			row, err := s.store.GetProductWithSettings(profileID, productID)
			if err != nil {
				return nil, err
			}
			if row == nil {
				return nil, productcontract.ErrNotFound
			}
		}
		for _, rule := range input.SupplyPricing.Overrides {
			row, err := s.store.GetProductWithSettings(profileID, rule.ProductID)
			if err != nil {
				return nil, err
			}
			if row == nil {
				return nil, productcontract.ErrNotFound
			}
			if rule.SKUID == 0 && len(row.Product.SKUs) == 0 {
				if _, err := ResolveSupplyUnitAmount(candidate, rule.ProductID, 0, row.Product.PriceAmount.Decimal, row.Product.CostPriceAmount.Decimal); err != nil {
					return nil, err
				}
			} else {
				found := rule.SKUID == 0
				for _, sku := range row.Product.SKUs {
					if rule.SKUID != 0 && rule.SKUID != sku.ID {
						continue
					}
					found = true
					if _, err := ResolveSupplyUnitAmount(candidate, rule.ProductID, sku.ID, sku.PriceAmount.Decimal, sku.CostPriceAmount.Decimal); err != nil {
						return nil, err
					}
				}
				if !found {
					return nil, productcontract.ErrProductSKUInvalid
				}
			}
		}
	}
	var updated *resellerdomain.Profile
	err := s.store.WithinManagementTransaction(func(repoTx resellercontract.ManagementStore) error {
		profile, err := repoTx.GetProfileByID(profileID)
		if err != nil {
			return err
		}
		if profile == nil {
			return productcontract.ErrNotFound
		}
		now := time.Now()
		if input.SupplyPricing != nil {
			if input.SupplyPricing.AllowedProductIDs == nil && profile.SupplyPricing != nil {
				input.SupplyPricing.AllowedProductIDs = profile.SupplyPricing.AllowedProductIDs
			}
			profile.SupplyPricing = input.SupplyPricing
		}
		profile.DefaultMarkupPercent = money.FromDecimal(input.DefaultMarkupPercent)
		profile.MaxMarkupPercent = money.FromDecimal(input.MaxMarkupPercent)
		if settlementStatus != "" {
			profile.SettlementStatus = settlementStatus
		}
		profile.ReviewedBy = &adminID
		profile.ReviewedAt = &now
		if err := repoTx.UpdateProfile(profile); err != nil {
			return err
		}
		updated = profile
		return nil
	})
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, productcontract.ErrNotFound
	}
	return s.store.GetProfileByID(profileID)
}

func (s *ManagementService) SubmitUserCustomDomain(userID uint, rawDomain string) (*resellerdomain.Domain, error) {
	if s == nil || s.store == nil || userID == 0 {
		return nil, productcontract.ErrNotFound
	}
	profile, err := s.store.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, resellercontract.ErrNotOpened
	}
	if profile.Status != resellerdomain.ProfileStatusActive {
		return nil, resellercontract.ErrProfileInactive
	}
	domain, err := normalizeAndValidateCustomDomain(rawDomain, s.cfg)
	if err != nil {
		return nil, err
	}
	return s.createCustomDomain(s.store, profile.ID, domain)
}

var applicationHostPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func validApplicationHost(host string) bool {
	if len(host) > 253 || !applicationHostPattern.MatchString(host) {
		return false
	}
	if _, err := publicsuffix.EffectiveTLDPlusOne(host); err != nil {
		return false
	}
	for _, zone := range []string{"xuegaogx.cc", "xuegaoai.com", "evoxt.com", "localhost", "local", "internal"} {
		if host == zone || strings.HasSuffix(host, "."+zone) {
			return false
		}
	}
	return true
}

func (s *ManagementService) createCustomDomain(store resellercontract.ManagementStore, profileID uint, domain string) (*resellerdomain.Domain, error) {
	// Bound the number of pending/provider allocations for each reseller.
	existingDomains, err := store.ListDomainsByResellerID(profileID)
	if err != nil {
		return nil, err
	}
	if len(existingDomains) >= 10 {
		return nil, resellercontract.ErrDomainInvalid
	}
	var token string
	var dns *resellerdomain.DomainDNS
	if s.cfg.OriginIPv4 != "" {
		ip, err := netip.ParseAddr(s.cfg.OriginIPv4)
		if err != nil || !ip.Is4() {
			return nil, resellercontract.ErrDomainInvalid
		}
		zone, err := publicsuffix.EffectiveTLDPlusOne(domain)
		if err != nil {
			return nil, resellercontract.ErrDomainInvalid
		}
		label := strings.TrimSuffix(strings.TrimSuffix(domain, zone), ".")
		txtHost := "_xuegao-verify"
		if label == "" {
			label = "@"
		} else {
			txtHost += "." + label
		}
		var proof [24]byte
		if _, err := rand.Read(proof[:]); err != nil {
			return nil, err
		}
		token = hex.EncodeToString(proof[:])
		dns = &resellerdomain.DomainDNS{A: ip.String(), RecordName: label, TXTHost: txtHost, TXTValue: token, Status: "pending_dns", UpdatedAt: time.Now()}
	}
	row, err := store.UpsertDomain(resellerdomain.Domain{
		VerificationToken: token, DNS: dns,
		ResellerID:         profileID,
		Domain:             domain,
		Type:               resellerdomain.DomainTypeCustom,
		VerificationStatus: resellerdomain.DomainVerificationPending,
		Status:             resellerdomain.DomainStatusPendingReview,
		IsPrimary:          false,
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "already exists") || strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, resellercontract.ErrDomainConflict
		}
		return nil, err
	}
	return row, nil
}

func (s *ManagementService) ApproveDomain(ctx context.Context, adminID, domainID uint) (*resellerdomain.Domain, error) {
	return s.updateDomainStatus(ctx, adminID, domainID, resellerdomain.DomainStatusActive)
}

func (s *ManagementService) DisableDomain(ctx context.Context, adminID, domainID uint) (*resellerdomain.Domain, error) {
	return s.updateDomainStatus(ctx, adminID, domainID, resellerdomain.DomainStatusDisabled)
}

func (s *ManagementService) SetPrimaryDomain(ctx context.Context, adminID, domainID uint) (*resellerdomain.Domain, error) {
	if s == nil || s.store == nil || adminID == 0 || domainID == 0 {
		return nil, productcontract.ErrNotFound
	}
	cacheDomains := make([]string, 0, 4)
	err := s.store.WithinManagementTransaction(func(repoTx resellercontract.ManagementStore) error {
		target, err := repoTx.GetDomainByIDForUpdate(domainID)
		if err != nil {
			return err
		}
		if target == nil {
			return productcontract.ErrNotFound
		}
		if target.Status != resellerdomain.DomainStatusActive || target.VerificationStatus != resellerdomain.DomainVerificationVerified {
			return resellercontract.ErrDomainStatusInvalid
		}
		domains, err := repoTx.ListDomainsByResellerID(target.ResellerID)
		if err != nil {
			return err
		}
		for i := range domains {
			domain := domains[i]
			nextPrimary := domain.ID == target.ID
			if domain.IsPrimary == nextPrimary {
				if domain.Domain != "" {
					cacheDomains = append(cacheDomains, domain.Domain)
				}
				continue
			}
			domain.IsPrimary = nextPrimary
			if err := repoTx.UpdateDomain(&domain); err != nil {
				return err
			}
			if domain.Domain != "" {
				cacheDomains = append(cacheDomains, domain.Domain)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, domain := range cacheDomains {
		_ = cache.DelResellerDomain(ctx, domain)
	}
	return s.store.GetDomainByID(domainID)
}

func (s *ManagementService) updateProfileReviewStatus(adminID, profileID uint, targetStatus, reason string) (*resellerdomain.Profile, error) {
	if s == nil || s.store == nil || adminID == 0 || profileID == 0 {
		return nil, productcontract.ErrNotFound
	}
	cacheDomains := make([]string, 0, 4)
	err := s.store.WithinManagementTransaction(func(repoTx resellercontract.ManagementStore) error {
		profile, err := repoTx.GetProfileByID(profileID)
		if err != nil {
			return err
		}
		if profile == nil {
			return productcontract.ErrNotFound
		}
		switch targetStatus {
		case resellerdomain.ProfileStatusRejected:
			if profile.Status != resellerdomain.ProfileStatusPendingReview {
				return resellercontract.ErrProfileStatusInvalid
			}
		case resellerdomain.ProfileStatusDisabled:
			if profile.Status != resellerdomain.ProfileStatusPendingReview && profile.Status != resellerdomain.ProfileStatusActive && profile.Status != resellerdomain.ProfileStatusRejected {
				return resellercontract.ErrProfileStatusInvalid
			}
		case resellerdomain.ProfileStatusActive:
			if profile.Status != resellerdomain.ProfileStatusDisabled {
				return resellercontract.ErrProfileStatusInvalid
			}
		default:
			return resellercontract.ErrProfileStatusInvalid
		}
		domains, err := repoTx.ListDomainsByResellerID(profile.ID)
		if err != nil {
			return err
		}
		for i := range domains {
			if domains[i].Domain != "" {
				cacheDomains = append(cacheDomains, domains[i].Domain)
			}
		}
		now := time.Now()
		profile.Status = targetStatus
		if targetStatus == resellerdomain.ProfileStatusRejected || targetStatus == resellerdomain.ProfileStatusDisabled {
			profile.RejectReason = strings.TrimSpace(reason)
		} else {
			profile.RejectReason = ""
		}
		profile.ReviewedBy = &adminID
		profile.ReviewedAt = &now
		return repoTx.UpdateProfile(profile)
	})
	if err != nil {
		return nil, err
	}
	for _, domain := range cacheDomains {
		_ = cache.DelResellerDomain(context.Background(), domain)
	}
	return s.store.GetProfileByID(profileID)
}

func (s *ManagementService) updateDomainStatus(ctx context.Context, adminID, domainID uint, targetStatus string) (*resellerdomain.Domain, error) {
	if s == nil || s.store == nil || adminID == 0 || domainID == 0 {
		return nil, productcontract.ErrNotFound
	}
	cacheDomains := make([]string, 0, 4)
	err := s.store.WithinManagementTransaction(func(repoTx resellercontract.ManagementStore) error {
		domain, err := repoTx.GetDomainByIDForUpdate(domainID)
		if err != nil {
			return err
		}
		if domain == nil {
			return productcontract.ErrNotFound
		}
		domains, err := repoTx.ListDomainsByResellerID(domain.ResellerID)
		if err != nil {
			return err
		}
		for i := range domains {
			if domains[i].Domain != "" {
				cacheDomains = append(cacheDomains, domains[i].Domain)
			}
		}
		switch targetStatus {
		case resellerdomain.DomainStatusActive:
			if domain.VerificationToken != "" && (domain.DNS == nil || domain.DNS.Status != "ready") {
				return resellercontract.ErrDomainStatusInvalid
			}
			if domain.Status != resellerdomain.DomainStatusPendingReview && domain.Status != resellerdomain.DomainStatusDisabled {
				return resellercontract.ErrDomainStatusInvalid
			}
			now := time.Now()
			domain.Status = resellerdomain.DomainStatusActive
			domain.VerificationStatus = resellerdomain.DomainVerificationVerified
			domain.VerifiedAt = &now
			if !hasActiveVerifiedPrimary(domains, domain.ID) {
				domain.IsPrimary = true
			}
		case resellerdomain.DomainStatusDisabled:
			if domain.Status != resellerdomain.DomainStatusPendingReview && domain.Status != resellerdomain.DomainStatusActive {
				return resellercontract.ErrDomainStatusInvalid
			}
			domain.Status = resellerdomain.DomainStatusDisabled
			wasPrimary := domain.IsPrimary
			domain.IsPrimary = false
			if wasPrimary {
				for i := range domains {
					candidate := domains[i]
					if candidate.ID == domain.ID || candidate.Status != resellerdomain.DomainStatusActive || candidate.VerificationStatus != resellerdomain.DomainVerificationVerified {
						continue
					}
					if !candidate.IsPrimary {
						candidate.IsPrimary = true
						if err := repoTx.UpdateDomain(&candidate); err != nil {
							return err
						}
					}
					break
				}
			}
		default:
			return resellercontract.ErrDomainStatusInvalid
		}
		if err := repoTx.UpdateDomain(domain); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, domain := range cacheDomains {
		_ = cache.DelResellerDomain(ctx, domain)
	}
	return s.store.GetDomainByID(domainID)
}

func validateResellerProfileMarkup(defaultMarkup, maxMarkup decimal.Decimal) error {
	if defaultMarkup.LessThan(decimal.Zero) || maxMarkup.LessThan(decimal.Zero) {
		return resellercontract.ErrProfileStatusInvalid
	}
	if maxMarkup.GreaterThan(decimal.Zero) && defaultMarkup.GreaterThan(maxMarkup) {
		return resellercontract.ErrProfileStatusInvalid
	}
	return nil
}

func hasActiveVerifiedPrimary(domains []resellerdomain.Domain, excludeID uint) bool {
	for i := range domains {
		domain := domains[i]
		if domain.ID == excludeID {
			continue
		}
		if domain.IsPrimary && domain.Status == resellerdomain.DomainStatusActive && domain.VerificationStatus == resellerdomain.DomainVerificationVerified {
			return true
		}
	}
	return false
}

func normalizeAndValidateCustomDomain(raw string, cfg config.ResellerConfig) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", resellercontract.ErrDomainInvalid
	}
	if strings.Contains(trimmed, "://") || strings.ContainsAny(trimmed, "/?#") {
		return "", resellercontract.ErrDomainInvalid
	}
	domain := resellercontract.NormalizeHost(trimmed)
	if domain == "" {
		return "", resellercontract.ErrDomainInvalid
	}
	for _, mainHost := range cfg.MainHosts {
		if domain == resellercontract.NormalizeHost(mainHost) {
			return "", resellercontract.ErrDomainMainHostNotAllowed
		}
	}
	base := resellercontract.NormalizeHost(cfg.SubdomainBase)
	if base != "" && (domain == base || strings.HasSuffix(domain, "."+base)) {
		return "", resellercontract.ErrDomainMainHostNotAllowed
	}
	return domain, nil
}

func normalizeAndValidateSystemSubdomain(raw string, base string, cfg config.ResellerConfig) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", resellercontract.ErrDomainInvalid
	}
	if strings.Contains(trimmed, "://") || strings.Contains(trimmed, ":") || strings.ContainsAny(trimmed, "/?#") || strings.ContainsAny(trimmed, " \t\r\n") {
		return "", resellercontract.ErrDomainInvalid
	}
	base = resellercontract.NormalizeHost(base)
	if base == "" {
		return "", resellercontract.ErrSubdomainBaseMissing
	}
	normalized := resellercontract.NormalizeHost(trimmed)
	if normalized == "" {
		return "", resellercontract.ErrDomainInvalid
	}
	domain := normalized
	if !strings.Contains(normalized, ".") {
		if !isValidResellerSubdomainLabel(normalized) {
			return "", resellercontract.ErrDomainInvalid
		}
		domain = normalized + "." + base
	}
	if domain == base || !strings.HasSuffix(domain, "."+base) {
		return "", resellercontract.ErrDomainInvalid
	}
	label := strings.TrimSuffix(domain, "."+base)
	if strings.Contains(label, ".") || !isValidResellerSubdomainLabel(label) {
		return "", resellercontract.ErrDomainInvalid
	}
	for _, mainHost := range cfg.MainHosts {
		if domain == resellercontract.NormalizeHost(mainHost) {
			return "", resellercontract.ErrDomainMainHostNotAllowed
		}
	}
	return domain, nil
}

func isValidResellerSubdomainLabel(label string) bool {
	if label == "" || len(label) > 63 {
		return false
	}
	if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
		return false
	}
	for _, ch := range label {
		switch {
		case ch >= 'a' && ch <= 'z':
		case ch >= '0' && ch <= '9':
		case ch == '-':
		default:
			return false
		}
	}
	return true
}

// UpdateDomainDNS records provider-issued DNS instructions; it does not approve a domain.
func (s *ManagementService) UpdateDomainDNS(adminID, domainID uint, input resellerdomain.DomainDNS) (*resellerdomain.Domain, error) {
	if s == nil || s.store == nil || adminID == 0 || domainID == 0 {
		return nil, productcontract.ErrNotFound
	}
	input.CNAME = strings.ToLower(strings.TrimSpace(input.CNAME))
	input.RecordName = strings.TrimSpace(input.RecordName)
	input.TXTHost = strings.TrimSpace(input.TXTHost)
	input.TXTValue = strings.TrimSpace(input.TXTValue)
	if input.CNAME == "" || len(input.CNAME) > 253 || strings.ContainsAny(input.CNAME, " /:\t\n") || len(input.RecordName) > 253 || len(input.TXTHost) > 253 || len(input.TXTValue) > 512 {
		return nil, resellercontract.ErrDomainInvalid
	}
	if input.Status != "pending_dns" && input.Status != "pending_tls" && input.Status != "ready" {
		return nil, resellercontract.ErrDomainInvalid
	}
	if (input.TXTHost == "") != (input.TXTValue == "") {
		return nil, resellercontract.ErrDomainInvalid
	}
	input.UpdatedAt = time.Now()
	err := s.store.WithinManagementTransaction(func(repo resellercontract.ManagementStore) error {
		row, err := repo.GetDomainByIDForUpdate(domainID)
		if err != nil {
			return err
		}
		if row == nil {
			return productcontract.ErrNotFound
		}
		if row.Type != resellerdomain.DomainTypeCustom || row.VerificationToken != "" {
			return resellercontract.ErrDomainInvalid
		}
		row.DNS = &input
		return repo.UpdateDomain(row)
	})
	if err != nil {
		return nil, err
	}
	return s.store.GetDomainByID(domainID)
}

func (s *ManagementService) RequestUserDomainCheck(userID, domainID uint) (*resellerdomain.Domain, error) {
	profile, err := s.store.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if profile == nil || profile.Status != resellerdomain.ProfileStatusActive {
		return nil, productcontract.ErrNotFound
	}
	err = s.store.WithinManagementTransaction(func(repo resellercontract.ManagementStore) error {
		row, err := repo.GetDomainByIDForUpdate(domainID)
		if err != nil {
			return err
		}
		if row == nil || row.ResellerID != profile.ID || row.Type != resellerdomain.DomainTypeCustom || row.Status == resellerdomain.DomainStatusDisabled {
			return productcontract.ErrNotFound
		}
		now := time.Now()
		if row.CheckLease != "" || (row.DNS != nil && now.Sub(row.DNS.UpdatedAt) < 30*time.Second) {
			return nil
		}
		row.NextCheckAt = &now
		return repo.UpdateDomain(row)
	})
	if err != nil {
		return nil, err
	}
	return s.store.GetDomainByID(domainID)
}
