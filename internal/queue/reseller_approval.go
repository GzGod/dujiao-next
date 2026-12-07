package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/hibiken/asynq"
	"time"
)

const TaskResellerApprovalEmail = "reseller:approval_email"

type ResellerApprovalEmail struct {
	ProfileID        uint
	ReviewedAtMicros int64
}

func (c *Client) EnqueueResellerApprovalEmail(id uint, reviewed time.Time) error {
	if !c.Enabled() {
		return errors.New("approval email queue disabled")
	}
	// PostgreSQL timestamps have microsecond precision.
	micros := reviewed.Round(time.Microsecond).UnixMicro()
	body, err := json.Marshal(ResellerApprovalEmail{id, micros})
	if err != nil {
		return err
	}
	_, err = c.client.Enqueue(asynq.NewTask(TaskResellerApprovalEmail, body), asynq.Queue(c.defaultQueue), asynq.TaskID(fmt.Sprintf("reseller-approved-%d-%d", id, micros)), asynq.Retention(24*time.Hour), asynq.MaxRetry(5))
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	return err
}
