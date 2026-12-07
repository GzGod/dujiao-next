package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/dujiao-next/internal/queue"
	"github.com/hibiken/asynq"
)

func (c *Consumer) handleResellerApprovalEmail(_ context.Context, task *asynq.Task) error {
	var msg queue.ResellerApprovalEmail
	if err := json.Unmarshal(task.Payload(), &msg); err != nil {
		return fmt.Errorf("invalid approval email: %w", asynq.SkipRetry)
	}
	profile, err := c.ResellerStore.GetProfileByID(msg.ProfileID)
	if err != nil {
		return err
	}
	if profile == nil || profile.Status != "active" || profile.User == nil || profile.ReviewedAt == nil {
		return nil
	}
	// Drivers may round or truncate the sub-microsecond portion on persistence.
	delta := profile.ReviewedAt.UnixMicro() - msg.ReviewedAtMicros
	if delta < -1 || delta > 1 {
		return nil
	}
	const link = "https://xuegaogx.cc/reseller/apply"
	subject, body := "分站申请已通过", "你的分站申请已通过。请使用申请账号登录建站向导，配置域名、选择商品并设置店铺外观。\n\n进入建站向导："+link
	switch profile.User.Locale {
	case "zh-TW":
		subject, body = "分站申請已通過", "你的分站申請已通過。請使用申請帳號登入建站精靈，設定網域、選擇商品並設定店舖外觀。\n\n進入建站精靈："+link
	case "en-US":
		subject, body = "Your storefront application was approved", "Sign in with the account you used to apply, then connect your domain, choose products and customize your storefront.\n\nOpen the setup wizard: "+link
	}
	return c.EmailSender.SendCustomEmail(profile.User.Email, subject, body)
}
