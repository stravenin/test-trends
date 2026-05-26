package stoplist

import (
	"context"
	"errors"
	"fmt"

	"test-trends/internal/normalizer"
)

var ErrInvalidWord = errors.New("invalid stop word")

type Service struct {
	repo  *Repository
	cache *Cache
}

func NewService(repo *Repository, cache *Cache) *Service {
	return &Service{
		repo:  repo,
		cache: cache,
	}
}

func (s *Service) Load(ctx context.Context) error {
	words, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	s.cache.Replace(words)
	return nil
}

func (s *Service) List(ctx context.Context) ([]Word, error) {
	return s.repo.List(ctx)
}

func (s *Service) Add(ctx context.Context, rawWord string) (Word, error) {
	word := normalizer.NormalizeQuery(rawWord)
	if word == "" || normalizer.QueryLength(word) > normalizer.MaxQueryLength {
		return Word{}, ErrInvalidWord
	}

	created, err := s.repo.Add(ctx, word)
	if err != nil {
		return Word{}, err
	}
	s.cache.Add(created)

	return created, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidWord)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.cache.Delete(id)
	return nil
}

func (s *Service) Allow(query string) bool {
	return s.cache.Allow(query)
}
