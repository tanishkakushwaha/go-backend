package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	sqlcdb "github.com/tanishkakushwaha/user-age-api/db/sqlc"
	"github.com/tanishkakushwaha/user-age-api/internal/models"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (models.User, error)
	GetByID(ctx context.Context, id int32) (models.User, error)
	List(ctx context.Context, limit, offset int32) ([]models.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (models.User, error)
	Delete(ctx context.Context, id int32) error
}

type userRepository struct {
	q sqlcdb.Querier
}

func NewUserRepository(q sqlcdb.Querier) UserRepository {
	return &userRepository{q: q}
}

func (r *userRepository) Create(ctx context.Context, name string, dob time.Time) (models.User, error) {
	row, err := r.q.CreateUser(ctx, sqlcdb.CreateUserParams{Name: name, Dob: toDate(dob)})
	if err != nil {
		return models.User{}, err
	}
	return toModel(row), nil
}

func (r *userRepository) GetByID(ctx context.Context, id int32) (models.User, error) {
	row, err := r.q.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, err
	}
	return toModel(row), nil
}

func (r *userRepository) List(ctx context.Context, limit, offset int32) ([]models.User, error) {
	rows, err := r.q.ListUsers(ctx, sqlcdb.ListUsersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	users := make([]models.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toModel(row))
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (models.User, error) {
	row, err := r.q.UpdateUser(ctx, sqlcdb.UpdateUserParams{ID: id, Name: name, Dob: toDate(dob)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, err
	}
	return toModel(row), nil
}

func (r *userRepository) Delete(ctx context.Context, id int32) error {
	affected, err := r.q.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func toDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

func toModel(u sqlcdb.User) models.User {
	return models.User{ID: u.ID, Name: u.Name, DOB: u.Dob.Time}
}
