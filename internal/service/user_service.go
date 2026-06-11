package service

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/tanishkakushwaha/user-age-api/internal/models"
	"github.com/tanishkakushwaha/user-age-api/internal/repository"
)

var ErrInvalidDOB = errors.New("dob must be a valid date in the past (YYYY-MM-DD)")

const (
	defaultLimit = 10
	maxLimit     = 100
)

type UserService struct {
	repo repository.UserRepository
	log  *zap.Logger
	now  func() time.Time
}

func NewUserService(repo repository.UserRepository, log *zap.Logger) *UserService {
	return &UserService{repo: repo, log: log, now: time.Now}
}

func (s *UserService) Create(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := s.parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}
	u, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	s.log.Info("user created", zap.Int32("id", u.ID))
	return toResponse(u), nil
}

func (s *UserService) Get(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}
	return s.toAgeResponse(u), nil
}

// List returns a page of users. Page and limit are normalized: page
// defaults to 1, limit defaults to 10 and is capped at 100.
func (s *UserService) List(ctx context.Context, page, limit int) ([]models.UserWithAgeResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	offset := (page - 1) * limit

	users, err := s.repo.List(ctx, int32(limit), int32(offset))
	if err != nil {
		return nil, err
	}
	out := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		out = append(out, s.toAgeResponse(u))
	}
	return out, nil
}

func (s *UserService) Update(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := s.parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}
	u, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	s.log.Info("user updated", zap.Int32("id", u.ID))
	return toResponse(u), nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.log.Info("user deleted", zap.Int32("id", id))
	return nil
}

func (s *UserService) parseDOB(v string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, v)
	if err != nil || t.After(s.now()) {
		return time.Time{}, ErrInvalidDOB
	}
	return t, nil
}

func toResponse(u models.User) models.UserResponse {
	return models.UserResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format(time.DateOnly)}
}

func (s *UserService) toAgeResponse(u models.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.DOB.Format(time.DateOnly),
		Age:  CalculateAge(u.DOB, s.now()),
	}
}
