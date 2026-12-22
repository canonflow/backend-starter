package session

import (
	"context"
	"errors"
	"time"

	"github.com/canonflow/backend-starter/internal/app/vars"
	"github.com/canonflow/backend-starter/pkg"
	"github.com/redis/go-redis/v9"
)

type Session struct {
	rdb     *redis.Client
	hmacKey string
}

func NewSession(
	rdb *redis.Client,
	hmacKey string,
) *Session {
	return &Session{
		rdb:     rdb,
		hmacKey: hmacKey,
	}
}

func (s *Session) key(token string) string {
	return "session:" + pkg.HMACSHA256(token, s.hmacKey)
}

// Set stores the hashed token into redis
func (s *Session) Set(ctx context.Context, token, userID string, ttl time.Duration) error {
	if err := s.rdb.Set(ctx, s.key(token), userID, ttl).Err(); err != nil {
		return err
	}

	return nil
}

// Validate returns the userID if the session active
func (s *Session) Validate(ctx context.Context, token string) (string, error) {
	userID, err := s.rdb.Get(ctx, s.key(token)).Result()
	if errors.Is(err, redis.Nil) {
		return "", vars.ErrSessionNotFound
	}

	return userID, err
}

// Logout Invalidates the session immediately.
func (s *Session) Logout(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, s.key(token)).Err()
}
