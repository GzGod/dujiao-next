package integrationtest

import (
	"github.com/dujiao-next/internal/constants"
	domain "github.com/dujiao-next/internal/modules/apicredential/domain"
	apicredentialhttp "github.com/dujiao-next/internal/modules/apicredential/transport/http"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

type guideReader struct {
	apicredentialhttp.UserService
	credential *domain.ApiCredential
}

func (r guideReader) GetByUserID(uint) (*domain.ApiCredential, error) { return r.credential, nil }

func TestGuideRequiresApprovedActiveCredential(t *testing.T) {
	for _, tc := range []struct {
		name       string
		credential *domain.ApiCredential
		allowed    bool
	}{
		{"missing", nil, false}, {"pending", &domain.ApiCredential{Status: constants.ApiCredentialStatusPendingReview, IsActive: true}, false},
		{"disabled", &domain.ApiCredential{Status: constants.ApiCredentialStatusApproved}, false},
		{"approved", &domain.ApiCredential{Status: constants.ApiCredentialStatusApproved, IsActive: true}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("user_id", uint(12))
			apicredentialhttp.NewUserHandler(guideReader{credential: tc.credential}).GetPartnerGuide(c)
			if (w.Code == 200) != tc.allowed || strings.Contains(w.Body.String(), "nodeSample") != tc.allowed || w.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatalf("unexpected documentation access, status %d", w.Code)
			}
		})
	}
}
