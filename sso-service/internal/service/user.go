package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"sso-service/internal/domain"
)

type UserService struct {
	repo  UserRepository
	cache CacheRepository

	cacheTTL time.Duration
}

func NewUserService(repo UserRepository, cache CacheRepository) *UserService {
	return &UserService{
		repo:     repo,
		cache:    cache,
		cacheTTL: 5 * time.Minute,
	}
}

func (us *UserService) CreateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	created, err := us.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	_ = us.cacheUser(ctx, created)
	return created, nil
}

func (us *UserService) GetUserByID(ctx context.Context, id uint64) (*domain.User, error) {
	if us.cache != nil {
		if u, ok := us.getCachedUser(ctx, userIDKey(id)); ok {
			return u, nil
		}
	}

	u, err := us.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = us.cacheUser(ctx, u)
	return u, nil
}

func (us *UserService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	if us.cache != nil {
		if u, ok := us.getCachedUser(ctx, userEmailKey(email)); ok {
			return u, nil
		}
	}

	u, err := us.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	_ = us.cacheUser(ctx, u)
	return u, nil
}

func (us *UserService) DeleteUser(ctx context.Context, id uint64) error {
	if err := us.repo.DeleteUser(ctx, id); err != nil {
		return err
	}

	if us.cache != nil {
		_ = us.cache.Delete(ctx, userIDKey(id))
	}
	return nil
}

func (us *UserService) ListUsers(ctx context.Context, skip, limit uint64) ([]domain.User, error) {
	return us.repo.ListUsers(ctx, skip, limit)
}

func (us *UserService) UpdateUser(ctx context.Context, user *domain.User) (*domain.User, error) {
	updated, err := us.repo.UpdateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	if us.cache != nil {
		// invalidate single user cache entries
		_ = us.cache.Delete(ctx, userIDKey(updated.ID))
		_ = us.cache.Delete(ctx, userEmailKey(updated.Email))
		_ = us.cacheUser(ctx, updated)
	}

	return updated, nil
}

func (us *UserService) cacheUser(ctx context.Context, u *domain.User) error {
	if us.cache == nil {
		return nil
	}

	b, err := json.Marshal(u)
	if err != nil {
		return err
	}

	_ = us.cache.Set(ctx, userIDKey(u.ID), b, us.cacheTTL)
	_ = us.cache.Set(ctx, userEmailKey(u.Email), b, us.cacheTTL)

	return nil
}

func (us *UserService) getCachedUser(ctx context.Context, key string) (*domain.User, bool) {
	b, err := us.cache.Get(ctx, key)
	if err != nil {
		return nil, false
	}
	var u domain.User
	if err := json.Unmarshal(b, &u); err != nil {
		return nil, false
	}
	return &u, true
}

func userIDKey(id uint64) string {
	return fmt.Sprintf("user:id:%d", id)
}

func userEmailKey(email string) string {
	return fmt.Sprintf("user:email:%s", email)
}
