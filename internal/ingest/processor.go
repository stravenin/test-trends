package ingest

import (
	"context"
	"time"

	"test-trends/internal/abuse"
	"test-trends/internal/aggregator"
	"test-trends/internal/consumer"
	"test-trends/internal/contract"
	"test-trends/internal/metrics"
	"test-trends/internal/stoplist"
)

type Processor struct {
	aggregator *aggregator.Aggregator
	stopWords  *stoplist.Service
	limiter    *abuse.Limiter
	metrics    *metrics.Metrics
}

func NewProcessor(agg *aggregator.Aggregator, stopWords *stoplist.Service, limiter *abuse.Limiter, metrics *metrics.Metrics) *Processor {
	return &Processor{
		aggregator: agg,
		stopWords:  stopWords,
		limiter:    limiter,
		metrics:    metrics,
	}
}

func (p *Processor) Process(_ context.Context, body []byte, now time.Time) consumer.Result {
	p.metrics.IncEvents()

	event, err := contract.DecodeAndValidateSearchEvent(body, now)
	if err != nil {
		p.metrics.IncInvalid()
		return consumer.ResultInvalid
	}

	if !p.stopWords.Allow(event.NormalizedQuery) {
		p.metrics.IncStopWordFiltered()
		return consumer.ResultAck
	}

	if !p.limiter.Allow(abuse.Event{
		Query:     event.NormalizedQuery,
		SessionID: event.SessionID,
		UserID:    event.UserID,
		IPHash:    event.IPHash,
	}, now) {
		p.metrics.IncAbuseFiltered()
		return consumer.ResultAck
	}

	p.aggregator.Add(event.NormalizedQuery, now)
	p.metrics.IncProcessed()
	p.metrics.SetUniqueQueries(p.aggregator.UniqueQueries())

	return consumer.ResultAck
}
