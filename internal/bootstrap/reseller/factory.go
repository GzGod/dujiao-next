package resellerbootstrap

import (
	"context"
	"github.com/dujiao-next/internal/app/container"
	"github.com/dujiao-next/internal/models"
	resellerapp "github.com/dujiao-next/internal/modules/reseller/application"
	resellercontract "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/modules/reseller/infrastructure/origin"
	railwayapi "github.com/dujiao-next/internal/modules/reseller/infrastructure/railwayapi"
	adminhttp "github.com/dujiao-next/internal/modules/reseller/transport/http/admin"
	userhttp "github.com/dujiao-next/internal/modules/reseller/transport/http/user"
	"github.com/dujiao-next/internal/upstream"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Handlers struct {
	User                *userhttp.UserHandler
	UserProductSetting  *userhttp.UserProductSettingHandler
	UserFinance         *userhttp.UserFinanceHandler
	UserOrder           *userhttp.UserOrderHandler
	AdminManagement     *adminhttp.AdminManagementHandler
	AdminProfileDetail  *adminhttp.AdminProfileDetailHandler
	AdminSiteConfig     *adminhttp.AdminSiteConfigHandler
	AdminProductSetting *adminhttp.AdminProductSettingHandler
	AdminOperations     *adminhttp.AdminOperationsHandler
	AdminFinance        *adminhttp.AdminFinanceHandler
}

func New(c *container.Container) Handlers {
	user := userhttp.NewUserHandler(
		c.ResellerManagementService,
		c.ResellerSiteConfigService,
		c.UploadService,
	)
	user.SetFrontendService(resellerapp.NewFrontendService(c.ResellerStore))
	userOrder := userhttp.NewUserOrderHandler(c.ResellerOrderService)
	if c.ProcurementOrderService != nil && c.SiteConnectionService != nil && models.DB != nil {
		procSvc := c.ProcurementOrderService
		connSvc := c.SiteConnectionService
		db := models.DB
		userOrder.RefreshRedemption = func(ctx context.Context, detail *resellercontract.OrderDetail) {
			if detail == nil || len(detail.Redemption) == 0 {
				return
			}
			for i := range detail.Redemption {
				entry := &detail.Redemption[i]
				if entry.Status == "completed" || entry.Status == "destroyed" {
					continue
				}
				proc, err := procSvc.GetByLocalOrderNo(entry.OrderNo)
				if err != nil || proc == nil || strings.TrimSpace(proc.UpstreamOrderNo) == "" {
					continue
				}
				conn, err := connSvc.GetByID(proc.ConnectionID)
				if err != nil || conn == nil {
					continue
				}
				adapter, err := connSvc.GetAdapter(conn)
				if err != nil || adapter == nil {
					continue
				}
				gptAdapter, ok := adapter.(*upstream.GptgetAdapter)
				if !ok {
					continue
				}
				subCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
				state, err := gptAdapter.InspectRedemption(subCtx, proc.UpstreamOrderNo)
				cancel()
				if err != nil || state == nil {
					continue
				}
				liveStatus := strings.TrimSpace(state.Progress)
				if liveStatus == "" || liveStatus == entry.Status {
					continue
				}
				now := time.Now()
				entry.Status = liveStatus
				entry.RecordedAt = now
				_ = db.Exec(
					"UPDATE fulfillments SET redemption_progress = ?, updated_at = ? WHERE order_id = ?",
					liveStatus, now, proc.LocalOrderID,
				).Error
			}
		}
	}
	return Handlers{
		User:               user,
		UserProductSetting: userhttp.NewUserProductSettingHandler(c.ResellerProductSettingService),
		UserFinance: userhttp.NewUserFinanceHandler(
			c.ResellerAccountingQuery,
			c.ResellerAccountingWithdraw,
		),
		UserOrder: userOrder,
		AdminManagement: adminhttp.NewAdminManagementHandler(
			c.ResellerManagementService, c.ResellerStore, c.AuthzAuditService,
		),
		AdminProfileDetail: adminhttp.NewAdminProfileDetailHandler(
			c.ResellerStore, c.ResellerProductSettingService, c.ResellerAccountingQuery, c.ResellerOrderService,
		),
		AdminSiteConfig: adminhttp.NewAdminSiteConfigHandler(
			c.ResellerSiteConfigService, c.ResellerStore, c.AuthzAuditService,
		),
		AdminProductSetting: adminhttp.NewAdminProductSettingHandler(
			c.ResellerProductSettingService, c.AuthzAuditService,
		),
		AdminOperations: adminhttp.NewAdminOperationsHandler(c.ResellerOperationsService),
		AdminFinance: adminhttp.NewAdminFinanceHandler(
			c.ResellerAccountingQuery,
			c.ResellerAccountingWithdraw,
		),
	}
}

var provisioningOnce sync.Once

// StartDomainProvisioning requires a project token rather than a CLI/account token.
func StartDomainProvisioning(c *container.Container) {
	token := strings.TrimSpace(os.Getenv("RESELLER_RAILWAY_TOKEN"))
	project := os.Getenv("RAILWAY_PROJECT_ID")
	environment := os.Getenv("RAILWAY_ENVIRONMENT_ID")
	service := os.Getenv("RAILWAY_SERVICE_ID")
	originIP := strings.TrimSpace(c.Config.Reseller.OriginIPv4)
	if !c.Config.Reseller.Enabled || (originIP == "" && (token == "" || project == "" || environment == "" || service == "")) {
		return
	}
	provisioningOnce.Do(func() {
		port, _ := strconv.Atoi(os.Getenv("PORT"))
		if port == 0 {
			port = 8080
		}
		provider := &railwayapi.Client{Token: token, ProjectID: project, EnvironmentID: environment, ServiceID: service, Port: port}
		worker := &resellerapp.DomainProvisioningService{Store: c.ResellerStore, Provider: provider}
		if originIP != "" {
			ip := netip.MustParseAddr(originIP)
			provider := origin.Provider{IP: ip, Directory: "/var/lib/aishop-domain-origin"}
			worker.Claim = c.ResellerStore.ClaimOriginDomainChecks
			worker.OriginCheck = provider.Check
		}
		go func() {
			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()
			for {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				_ = worker.Sync(ctx)
				cancel()
				<-ticker.C
			}
		}()
	})
}
