package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pavel97go/users/internal/usecase"
)

// удобно для моков
type DB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type Repositories struct {
	UserRepo     usecase.UserRepository
	TaskRepo     usecase.TaskRepository
	UserTaskRepo usecase.UserTaskRepository
}

func NewRepositories(db DB) *Repositories {
	return &Repositories{
		UserRepo:     NewUserRepository(db),
		TaskRepo:     NewTaskRepository(db),
		UserTaskRepo: NewUserTaskRepository(db),
	}
}
