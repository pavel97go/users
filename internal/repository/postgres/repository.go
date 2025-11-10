package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/pavel97go/users/internal/apperr"
	"github.com/pavel97go/users/internal/models"
	"github.com/pavel97go/users/internal/usecase"
)

// имплементации соответствуют интерфейсам usecase
var (
	_ usecase.UserRepository     = (*UserRepository)(nil)
	_ usecase.TaskRepository     = (*TaskRepository)(nil)
	_ usecase.UserTaskRepository = (*UserTaskRepository)(nil)
)

type UserRepository struct {
	db DB
}

func NewUserRepository(db DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(id int64) (*models.User, error) {
	ctx := context.Background()

	row := r.db.QueryRow(ctx, `
		SELECT id, username, points, referrer_id, created_at
		FROM users
		WHERE id = $1
	`, id)

	var u models.User
	var refID *int64

	err := row.Scan(&u.ID, &u.Username, &u.Points, &refID, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}

	u.ReferrerID = refID

	return &u, nil
}

func (r *UserRepository) Create(username string) (*models.User, error) {
	ctx := context.Background()

	row := r.db.QueryRow(ctx, `
		INSERT INTO users (username)
		VALUES ($1)
		RETURNING id, username, points, referrer_id, created_at
	`, username)

	var u models.User
	var refID *int64

	if err := row.Scan(&u.ID, &u.Username, &u.Points, &refID, &u.CreatedAt); err != nil {
		return nil, err
	}

	u.ReferrerID = refID

	return &u, nil
}

func (r *UserRepository) UpdatePoints(id int64, delta int64) error {
	ctx := context.Background()

	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET points = points + $1
		WHERE id = $2
	`, delta, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}

	return nil
}

func (r *UserRepository) SetReferrer(userID, referrerID int64) error {
	ctx := context.Background()

	tag, err := r.db.Exec(ctx, `
		UPDATE users
		SET referrer_id = $1
		WHERE id = $2
		  AND referrer_id IS NULL
	`, referrerID, userID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}

	return nil
}

func (r *UserRepository) GetLeaderboard(limit int) ([]models.LeaderboardItemDTO, error) {
	ctx := context.Background()

	rows, err := r.db.Query(ctx, `
		SELECT id, username, points
		FROM users
		ORDER BY points DESC, id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.LeaderboardItemDTO
	for rows.Next() {
		var item models.LeaderboardItemDTO
		if err := rows.Scan(&item.UserID, &item.Username, &item.Points); err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

type TaskRepository struct {
	db DB
}

func NewTaskRepository(db DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) GetByCode(code string) (*models.Task, error) {
	ctx := context.Background()

	row := r.db.QueryRow(ctx, `
		SELECT id, code, description, reward
		FROM tasks
		WHERE code = $1
	`, code)

	var t models.Task
	if err := row.Scan(&t.ID, &t.Code, &t.Description, &t.Reward); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *TaskRepository) GetByID(id int64) (*models.Task, error) {
	ctx := context.Background()

	row := r.db.QueryRow(ctx, `
		SELECT id, code, description, reward
		FROM tasks
		WHERE id = $1
	`, id)

	var t models.Task
	if err := row.Scan(&t.ID, &t.Code, &t.Description, &t.Reward); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperr.ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

type UserTaskRepository struct {
	db DB
}

func NewUserTaskRepository(db DB) *UserTaskRepository {
	return &UserTaskRepository{db: db}
}

func (r *UserTaskRepository) HasUserCompletedTask(userID, taskID int64) (bool, error) {
	ctx := context.Background()

	row := r.db.QueryRow(ctx, `
		SELECT 1
		FROM user_tasks
		WHERE user_id = $1 AND task_id = $2
	`, userID, taskID)

	var v int
	err := row.Scan(&v)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *UserTaskRepository) CreateUserTask(userID, taskID int64) error {
	ctx := context.Background()

	_, err := r.db.Exec(ctx, `
		INSERT INTO user_tasks (user_id, task_id)
		VALUES ($1, $2)
	`, userID, taskID)
	return err
}

func (r *UserTaskRepository) GetCompletedTasksByUser(userID int64) ([]models.Task, error) {
	ctx := context.Background()

	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.code, t.description, t.reward
		FROM user_tasks ut
		JOIN tasks t ON t.id = ut.task_id
		WHERE ut.user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Code, &t.Description, &t.Reward); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
