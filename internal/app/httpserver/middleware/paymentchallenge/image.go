package paymentchallenge

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"github.com/dujiao-next/internal/cache"
	"github.com/gin-gonic/gin"
	captcha "github.com/mojocn/base64Captcha"
	"math/big"
	"os"
	"strings"
	"time"
)

func PaymentImageEnabled() bool { return os.Getenv("PAYMENT_IMAGE_CAPTCHA") == "1" }

func imageKey(c *gin.Context, id string) string {
	return "payment:image:" + challengeHost(c) + ":" + id
}

func PaymentImageChallenge(c *gin.Context, data gin.H) error {
	data["image_required"] = PaymentImageEnabled()
	if !PaymentImageEnabled() {
		return nil
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	answer := fmt.Sprintf("%06d", n.Int64())
	driver := captcha.NewDriverString(68, 212, 14, captcha.OptionShowSineLine|captcha.OptionShowSlimeLine, 6, "0123456789", nil, nil, nil)
	item, err := driver.DrawCaptcha(answer)
	if err != nil {
		return err
	}
	id := rand.Text()
	if err := cache.SetJSONRequired(c.Request.Context(), imageKey(c, id), answer, 3*time.Minute); err != nil {
		return err
	}
	data["image_id"] = id
	data["image_base64"] = item.EncodeB64string()
	return nil
}

func VerifyPaymentImage(c *gin.Context) bool {
	return verifyImage(c, cache.GetDelJSONRequired)
}

func verifyImage(c *gin.Context, take func(context.Context, string, interface{}) (bool, error)) bool {
	id := c.GetHeader("X-Payment-Image-Id")
	if len(id) < 26 || len(id) > 64 || strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return false
	}
	var expected string
	ok, err := take(c.Request.Context(), imageKey(c, id), &expected)
	return err == nil && ok && len(expected) == 6 && subtle.ConstantTimeCompare([]byte(expected), []byte(c.GetHeader("X-Payment-Image-Answer"))) == 1
}
