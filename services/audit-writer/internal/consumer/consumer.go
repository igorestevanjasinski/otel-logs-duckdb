package consumer

import (
	"context"
	"sync"

	"github.com/IBM/sarama"
	"go.uber.org/zap"

	"audit-writer/internal/audit"
)

// Consumer reads from Kafka, parses OTLP JSON, and calls the handler for each batch of events.
type Consumer struct {
	client   sarama.ConsumerGroup
	topics   []string
	handler  func(ctx context.Context, events []*audit.Event) error
	logger   *zap.Logger
	ready    chan bool
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// New creates a Kafka consumer that passes parsed audit events to handler.
func New(brokers []string, groupID string, topics []string, handler func(ctx context.Context, events []*audit.Event) error, logger *zap.Logger) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_0_0_0
	cfg.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRoundRobin()}
	client, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Consumer{
		client:  client,
		topics:  topics,
		handler: handler,
		logger:  logger,
		ready:   make(chan bool),
		ctx:     ctx,
		cancel:  cancel,
	}, nil
}

// ConsumeClaim implements sarama.ConsumerGroupHandler.
func (c *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case msg, ok := <-claim.Messages():
			if !ok {
				return nil
			}
			events, err := ExtractAuditEventsFromOTLPJSON(msg.Value)
			if err != nil {
				c.logger.Warn("otlp parse error", zap.Error(err), zap.Int32("partition", msg.Partition), zap.Int64("offset", msg.Offset))
				session.MarkMessage(msg, "")
				continue
			}
			if len(events) == 0 {
				session.MarkMessage(msg, "")
				continue
			}
			if err := c.handler(session.Context(), events); err != nil {
				c.logger.Error("handler error (buffer/flush)", zap.Error(err), zap.Int("events", len(events)), zap.Int32("partition", msg.Partition), zap.Int64("offset", msg.Offset))
				// do not mark message so it can be retried
				continue
			}
			c.logger.Debug("message processed", zap.Int("events", len(events)), zap.Int32("partition", msg.Partition), zap.Int64("offset", msg.Offset))
			session.MarkMessage(msg, "")
		case <-session.Context().Done():
			return nil
		}
	}
}

// Setup implements sarama.ConsumerGroupHandler.
func (c *Consumer) Setup(session sarama.ConsumerGroupSession) error {
	close(c.ready)
	return nil
}

// Cleanup implements sarama.ConsumerGroupHandler.
func (c *Consumer) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

// Run starts consuming in a loop (rejoins on errors).
func (c *Consumer) Run() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			if err := c.client.Consume(c.ctx, c.topics, c); err != nil {
				c.logger.Error("kafka consume loop error", zap.Error(err))
			}
			if c.ctx.Err() != nil {
				return
			}
		}
	}()
	<-c.ready
}

// Close stops the consumer.
func (c *Consumer) Close() error {
	c.cancel()
	c.wg.Wait()
	return c.client.Close()
}
