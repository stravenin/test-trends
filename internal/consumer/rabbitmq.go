package consumer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct {
	URL        string
	Exchange   string
	Queue      string
	RoutingKey string
	DLX        string
	DLQ        string
}

type Result int

const (
	ResultAck Result = iota
	ResultInvalid
)

type Processor interface {
	Process(ctx context.Context, body []byte, now time.Time) Result
}

type Metrics interface {
	IncRabbitAcked()
	IncRabbitNacked()
	IncRabbitReconnects()
}

type Consumer struct {
	cfg       Config
	processor Processor
	metrics   Metrics
	logger    *slog.Logger
}

func New(cfg Config, processor Processor, metrics Metrics, logger *slog.Logger) *Consumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &Consumer{
		cfg:       cfg,
		processor: processor,
		metrics:   metrics,
		logger:    logger,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		connected, err := c.runOnce(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if connected && c.metrics != nil {
			c.metrics.IncRabbitReconnects()
		}
		c.logger.Warn("rabbitmq consumer disconnected", slog.String("error", err.Error()))

		timer := time.NewTimer(2 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (c *Consumer) runOnce(ctx context.Context) (bool, error) {
	conn, err := amqp.Dial(c.cfg.URL)
	if err != nil {
		return false, fmt.Errorf("connect rabbitmq: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return true, fmt.Errorf("open rabbitmq channel: %w", err)
	}
	defer ch.Close()

	if err := c.declare(ch); err != nil {
		return true, err
	}

	if err := ch.Qos(100, 0, false); err != nil {
		return true, fmt.Errorf("set qos: %w", err)
	}

	deliveries, err := ch.Consume(
		c.cfg.Queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return true, fmt.Errorf("consume queue %s: %w", c.cfg.Queue, err)
	}

	for {
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case delivery, ok := <-deliveries:
			if !ok {
				return true, fmt.Errorf("deliveries channel closed")
			}
			c.handleDelivery(ctx, delivery)
		}
	}
}

func (c *Consumer) declare(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(c.cfg.Exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange %s: %w", c.cfg.Exchange, err)
	}
	if err := ch.ExchangeDeclare(c.cfg.DLX, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dlx %s: %w", c.cfg.DLX, err)
	}

	if _, err := ch.QueueDeclare(c.cfg.DLQ, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dlq %s: %w", c.cfg.DLQ, err)
	}
	if err := ch.QueueBind(c.cfg.DLQ, "#", c.cfg.DLX, false, nil); err != nil {
		return fmt.Errorf("bind dlq %s: %w", c.cfg.DLQ, err)
	}

	args := amqp.Table{"x-dead-letter-exchange": c.cfg.DLX}
	if _, err := ch.QueueDeclare(c.cfg.Queue, true, false, false, false, args); err != nil {
		return fmt.Errorf("declare queue %s: %w", c.cfg.Queue, err)
	}
	if err := ch.QueueBind(c.cfg.Queue, c.cfg.RoutingKey, c.cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue %s: %w", c.cfg.Queue, err)
	}

	return nil
}

func (c *Consumer) handleDelivery(ctx context.Context, delivery amqp.Delivery) {
	result := c.processor.Process(ctx, delivery.Body, time.Now().UTC())

	switch result {
	case ResultAck:
		if err := delivery.Ack(false); err != nil {
			c.logger.Warn("ack rabbitmq message", slog.String("error", err.Error()))
			return
		}
		if c.metrics != nil {
			c.metrics.IncRabbitAcked()
		}
	case ResultInvalid:
		if err := delivery.Nack(false, false); err != nil {
			c.logger.Warn("nack invalid rabbitmq message", slog.String("error", err.Error()))
			return
		}
		if c.metrics != nil {
			c.metrics.IncRabbitNacked()
		}
	default:
		if err := delivery.Nack(false, false); err != nil {
			c.logger.Warn("nack unknown rabbitmq result", slog.String("error", err.Error()))
			return
		}
		if c.metrics != nil {
			c.metrics.IncRabbitNacked()
		}
	}
}
