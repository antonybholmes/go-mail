package store

import (
	"context"
	"sync"

	"github.com/antonybholmes/go-jobs"
)

var (
	queue jobs.MailQueue
	once  sync.Once
)

// Init initializes the mail store with the given mail queue.
// It ensures that the initialization happens only once. The
// mail store represents a global mail queue for sending emails.
func Init(q jobs.MailQueue) {
	once.Do(func() {
		queue = q
	})
}

// // SendMail adds an email to the mail queue
// func Instance() jobs.MailQueue {
// 	return queue
// }

func SendMail(ctx context.Context, mail *jobs.MailQueueItem) error {
	return queue.SendMail(ctx, mail)
}
