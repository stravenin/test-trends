package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"test-trends/internal/contract"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var cfg publisherConfig
	flag.StringVar(&cfg.rabbitURL, "rabbit-url", "", "RabbitMQ connection URL")
	flag.StringVar(&cfg.exchange, "exchange", "search.events", "RabbitMQ exchange")
	flag.StringVar(&cfg.routingKey, "routing-key", "search.query", "RabbitMQ routing key")
	flag.StringVar(&cfg.query, "query", "", "Search query")
	flag.StringVar(&cfg.userID, "user-id", "", "User ID")
	flag.StringVar(&cfg.sessionID, "session-id", "", "Session ID")
	flag.StringVar(&cfg.ipHash, "ip-hash", "", "IP hash")
	flag.IntVar(&cfg.count, "count", 1, "Number of events")
	flag.Parse()

	if cfg.rabbitURL == "" || cfg.query == "" || cfg.sessionID == "" || cfg.ipHash == "" {
		return fmt.Errorf("--rabbit-url, --query, --session-id and --ip-hash are required")
	}
	if cfg.count <= 0 {
		return fmt.Errorf("--count must be positive")
	}

	conn, err := amqp.Dial(cfg.rabbitURL)
	if err != nil {
		return fmt.Errorf("connect rabbitmq: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(cfg.exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for range cfg.count {
		eventID, err := newEventID()
		if err != nil {
			return err
		}
		event := contract.SearchEvent{
			EventID:   eventID,
			Query:     cfg.query,
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
			SessionID: cfg.sessionID,
			IPHash:    cfg.ipHash,
			UserID:    cfg.userID,
		}
		body, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshal event: %w", err)
		}

		if err := ch.PublishWithContext(ctx, cfg.exchange, cfg.routingKey, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		}); err != nil {
			return fmt.Errorf("publish event: %w", err)
		}
	}

	fmt.Fprintf(os.Stdout, "sent=%d\n", cfg.count)
	return nil
}

type publisherConfig struct {
	rabbitURL  string
	exchange   string
	routingKey string
	query      string
	userID     string
	sessionID  string
	ipHash     string
	count      int
}

func newEventID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate event id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}
