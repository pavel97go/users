package usecase

import "github.com/pavel97go/users/internal/models"

type UserRepository interface {
	GetByID(id int64) (*models.User, error)
	Create(username string) (*models.User, error)
	UpdatePoints(id int64, delta int64) error
	SetReferrer(userID, referrerID int64) error
	GetLeaderboard(limit int) ([]models.LeaderboardItemDTO, error)
}

type TaskRepository interface {
	GetByCode(code string) (*models.Task, error)
	GetByID(id int64) (*models.Task, error)
}

type UserTaskRepository interface {
	HasUserCompletedTask(userID, taskID int64) (bool, error)
	CreateUserTask(userID, taskID int64) error
	GetCompletedTasksByUser(userID int64) ([]models.Task, error)
}

type UserUsecaseInterface interface {
	GetStatus(userID int64) (*models.UserStatusDTO, error)
	CompleteTask(userID int64, taskCode string) error
	SetReferrer(userID, referrerID int64) error
	GetLeaderboard(limit int) ([]models.LeaderboardItemDTO, error)
}
