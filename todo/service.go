package todo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"todo-list-api/domain"

	"github.com/redis/go-redis/v9"
)

type service struct {
	repo TodoRepo
	rdb  *redis.Client
}

func NewService(repo TodoRepo, rdb *redis.Client) Service {
	return &service{
		repo: repo,
		rdb:  rdb,
	}
}

func (s *service) Create(t domain.Todo) (*domain.Todo, error) {
	todo, err := s.repo.Create(t)
	if err == nil {
		s.invalidateCache(t.UserID)
	}
	return todo, err
}

func (s *service) List(userID, page, limit int) ([]*domain.Todo, int, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("todos:user:%d:page:%d:limit:%d", userID, page, limit)

	// Try to get from cache
	val, err := s.rdb.Get(ctx, cacheKey).Result()
	if err == nil {
		var result struct {
			Data  []*domain.Todo `json:"data"`
			Total int            `json:"total"`
		}
		if err := json.Unmarshal([]byte(val), &result); err == nil {
			return result.Data, result.Total, nil
		}
	}

	// Cache miss, get from repo
	todos, total, err := s.repo.List(userID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Save to cache
	cacheData := struct {
		Data  []*domain.Todo `json:"data"`
		Total int            `json:"total"`
	}{
		Data:  todos,
		Total: total,
	}
	if jsonStr, err := json.Marshal(cacheData); err == nil {
		s.rdb.Set(ctx, cacheKey, jsonStr, 10*time.Minute)
	}

	return todos, total, nil
}

func (s *service) Update(t domain.Todo) (*domain.Todo, error) {
	existing, err := s.repo.GetByID(t.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("todo not found")
	}
	if existing.UserID != t.UserID {
		return nil, errors.New("forbidden")
	}

	todo, err := s.repo.Update(t)
	if err == nil {
		s.invalidateCache(t.UserID)
	}
	return todo, err
}

func (s *service) Delete(id, userID int) error {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("todo not found")
	}
	if existing.UserID != userID {
		return errors.New("forbidden")
	}

	err = s.repo.Delete(id, userID)
	if err == nil {
		s.invalidateCache(userID)
	}
	return err
}

func (s *service) GetByID(id, userID int) (*domain.Todo, error) {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("todo not found")
	}
	if existing.UserID != userID {
		return nil, errors.New("forbidden")
	}
	return existing, nil
}

func (s *service) invalidateCache(userID int) {
	ctx := context.Background()
	keyPattern := fmt.Sprintf("todos:user:%d:*", userID)
	iter := s.rdb.Scan(ctx, 0, keyPattern, 0).Iterator()
	for iter.Next(ctx) {
		s.rdb.Del(ctx, iter.Val())
	}
}
