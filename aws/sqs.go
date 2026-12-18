package aws

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/antonybholmes/go-jobs"
	email "github.com/antonybholmes/go-mail"
	"github.com/antonybholmes/go-sys/log"
	websys "github.com/antonybholmes/go-web/aws"
	webforms "github.com/antonybholmes/go-web/forms"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type (
	SQSMailConsumer struct {
		Consumer     *websys.SQSConsumer
		EmailHandler email.MailQueue
	}

	SQSMailQueue struct {
		Store *websys.SQSStore
		From  *webforms.EmailAddress
	}
)

func NewSQSEmailConsumer(consumer *websys.SQSConsumer,
	emailHandler email.MailQueue,
) *SQSMailConsumer {

	return &SQSMailConsumer{
		Consumer:     consumer,
		EmailHandler: emailHandler,
	}
}

// Consume starts consuming messages from the SQS queue.
// This is a long-running function that continuously polls the queue for messages.
func (c *SQSMailConsumer) Consume(ctx context.Context) {

	log.Debug().Msgf("start sqs email consumer for %s", c.Consumer.Store.QueueURL)

	c.Consumer.Consume(ctx, func(ctx context.Context, message sqstypes.Message) error {
		messageID := "<unknown>"
		if message.MessageId != nil {
			messageID = *message.MessageId
		}

		if message.Body == nil || message.ReceiptHandle == nil {
			return fmt.Errorf("message %s has no body or receipt handle", messageID)

		}

		var m jobs.MailQueueItem
		if err := json.Unmarshal([]byte(*message.Body), &m); err != nil {
			return fmt.Errorf("decode message %s: %w", messageID, err)
		}

		if err := c.EmailHandler.SendMail(ctx, &m); err != nil {
			return fmt.Errorf("send message %s: %w", messageID, err)
		}

		if err := c.Consumer.Store.DeleteMessage(ctx, message); err != nil {
			return fmt.Errorf("delete message %s: %w", messageID, err)
		}

		return nil
	})

}

// func processSqsMessages(client *sqs.Client, ctx context.Context, resp *sqs.ReceiveMessageOutput) error {

// 	var errs []error
// 	for _, message := range resp.Messages {
// 		if err := processSqsMessage(client, ctx, message); err != nil {
// 			errs = append(errs, err)
// 			continue
// 		}
// 	}

// 	if len(errs) > 0 {
// 		return errors.Join(errs...)
// 	}

// 	return nil
// }

func NewSQSMailQueue(client *sqs.Client,
	from *webforms.EmailAddress,
	queueUrl string) *SQSMailQueue {
	// ctx := context.Background()

	// // Load AWS config (region and credentials)
	// cfg, err := config.LoadDefaultConfig(ctx)
	// if err != nil {
	// 	log.Fatal().Msgf("unable to load SDK config: %v", err)
	// }

	//sqs := sqs.NewFromConfig(cfg)

	store := websys.NewSQSStore(client, queueUrl)

	return &SQSMailQueue{From: from, Store: store}
}

// SendMail sends an email message to the SQS queue.
// The message is serialized as JSON and includes message attributes.
func (q *SQSMailQueue) SendMail(ctx context.Context, mail *jobs.MailQueueItem) error {

	// Fix from
	mail.From = q.From

	body, err := json.Marshal(mail)

	if err != nil {
		return err
	}

	err = q.Store.Send(ctx, body)

	// Send to SQS
	// _, err = queue.client.SendMessage(ctx, &sqs.SendMessageInput{
	// 	QueueUrl:    aws.String(queue.client.QueueUrl()),
	// 	MessageBody: aws.String(string(body)),
	// 	// Optional: add message attributes
	// 	MessageAttributes: map[string]sqstypes.MessageAttributeValue{
	// 		"type": {
	// 			DataType:    AwsTypeString,
	// 			StringValue: AwsEmailValue,
	// 		},
	// 	},
	// })

	return err
}
