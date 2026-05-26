package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"test-trends/internal/contract"
)

var popularQueries = []string{
	"iphone 17",
	"кроссовки",
	"платье",
	"ноутбук",
	"детская коляска",
	"наушники",
	"рюкзак",
	"кофемашина",
	"lego",
	"зимняя куртка",
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var cfg loadgenConfig
	flag.StringVar(&cfg.rabbitURL, "rabbit-url", "", "RabbitMQ connection URL")
	flag.StringVar(&cfg.exchange, "exchange", "search.events", "RabbitMQ exchange")
	flag.StringVar(&cfg.routingKey, "routing-key", "search.query", "RabbitMQ routing key")
	flag.IntVar(&cfg.rate, "rate", 1000, "Events per second")
	flag.DurationVar(&cfg.duration, "duration", 60*time.Second, "Test duration")
	flag.IntVar(&cfg.uniqueSessions, "unique-sessions", 10000, "Number of unique sessions")
	flag.IntVar(&cfg.uniqueIPs, "unique-ips", 1000, "Number of unique IP hashes")
	flag.IntVar(&cfg.uniqueUsers, "unique-users", 0, "Number of unique users, 0 means guest events")
	flag.Parse()

	if cfg.rabbitURL == "" {
		return fmt.Errorf("--rabbit-url is required")
	}
	if cfg.rate <= 0 {
		return fmt.Errorf("--rate must be positive")
	}
	if cfg.duration <= 0 {
		return fmt.Errorf("--duration must be positive")
	}
	if cfg.uniqueSessions <= 0 || cfg.uniqueIPs <= 0 || cfg.uniqueUsers < 0 {
		return fmt.Errorf("--unique-sessions and --unique-ips must be positive, --unique-users must be non-negative")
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

	ctx, cancel := context.WithTimeout(context.Background(), cfg.duration+10*time.Second)
	defer cancel()

	interval := time.Second / time.Duration(cfg.rate)
	if interval <= 0 {
		interval = time.Nanosecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	deadline := time.NewTimer(cfg.duration)
	defer deadline.Stop()

	start := time.Now()
	var sent, failed int64

	for {
		select {
		case <-deadline.C:
			actualDuration := time.Since(start)
			actualRate := float64(sent) / actualDuration.Seconds()
			fmt.Fprintf(os.Stdout, "sent=%d\nfailed=%d\nduration=%s\nactual_rate=%.0f events/sec\n", sent, failed, actualDuration.Round(time.Millisecond), actualRate)
			return nil
		case <-ticker.C:
			if err := publishRandomEvent(ctx, ch, cfg); err != nil {
				failed++
				continue
			}
			sent++
		}
	}
}

type loadgenConfig struct {
	rabbitURL      string
	exchange       string
	routingKey     string
	rate           int
	duration       time.Duration
	uniqueSessions int
	uniqueIPs      int
	uniqueUsers    int
}

func publishRandomEvent(ctx context.Context, ch *amqp.Channel, cfg loadgenConfig) error {
	eventID, err := newEventID()
	if err != nil {
		return err
	}

	userID := ""
	if cfg.uniqueUsers > 0 {
		userID = fmt.Sprintf("user_%d", mathrand.IntN(cfg.uniqueUsers))
	}

	event := contract.SearchEvent{
		EventID:   eventID,
		Query:     randomQuery(),
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		SessionID: fmt.Sprintf("sess_%d", mathrand.IntN(cfg.uniqueSessions)),
		IPHash:    fmt.Sprintf("sha256:ip_%d", mathrand.IntN(cfg.uniqueIPs)),
		UserID:    userID,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	return ch.PublishWithContext(ctx, cfg.exchange, cfg.routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}

func randomQuery() string {
	if mathrand.IntN(100) < 85 {
		return popularQueries[mathrand.IntN(len(popularQueries))]
	}
	return fmt.Sprintf("query noise %d", mathrand.IntN(100000))
}

func newEventID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate event id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}
