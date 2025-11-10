package usecase

import (
	"github.com/pavel97go/users/internal/apperr"
	"github.com/pavel97go/users/internal/models"
)

type UserUsecase struct {
	userRepo       UserRepository
	taskRepo       TaskRepository
	userTaskRepo   UserTaskRepository
	referralReward int64
}

func NewUserUsecase(
	userRepo UserRepository,
	taskRepo TaskRepository,
	userTaskRepo UserTaskRepository,
) *UserUsecase {
	return &UserUsecase{
		userRepo:       userRepo,
		taskRepo:       taskRepo,
		userTaskRepo:   userTaskRepo,
		referralReward: 50,
	}
}

var _ UserUsecaseInterface = (*UserUsecase)(nil)

func (uc *UserUsecase) GetStatus(userID int64) (*models.UserStatusDTO, error) {
	if userID <= 0 {
		return nil, apperr.ErrInvalidInput
	}

	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return nil, mapError(err)
	}

	tasks, err := uc.userTaskRepo.GetCompletedTasksByUser(userID)
	if err != nil {
		return nil, mapError(err)
	}

	return &models.UserStatusDTO{
		User:           user,
		CompletedTasks: tasks,
	}, nil
}

func (uc *UserUsecase) CompleteTask(userID int64, taskCode string) error {
	if userID <= 0 {
		return apperr.ErrInvalidInput
	}
	if taskCode == "" {
		return apperr.ErrInvalidInput
	}

	task, err := uc.taskRepo.GetByCode(taskCode)
	if err != nil {
		return mapError(err)
	}

	already, err := uc.userTaskRepo.HasUserCompletedTask(userID, task.ID)
	if err != nil {
		return mapError(err)
	}
	if already {
		return apperr.ErrAlreadyCompleted
	}

	if err := uc.userTaskRepo.CreateUserTask(userID, task.ID); err != nil {
		return mapError(err)
	}

	if err := uc.userRepo.UpdatePoints(userID, task.Reward); err != nil {
		return mapError(err)
	}

	return nil
}

func (uc *UserUsecase) SetReferrer(userID, referrerID int64) error {
	if userID <= 0 {
		return apperr.ErrInvalidInput
	}
	if referrerID <= 0 {
		return apperr.ErrInvalidInput
	}
	if userID == referrerID {
		return apperr.ErrInvalidReferrer
	}

	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return mapError(err)
	}
	if user.ReferrerID != nil {
		return apperr.ErrAlreadyHasReferrer
	}

	referrer, err := uc.userRepo.GetByID(referrerID)
	if err != nil {
		if isCode(err, apperr.ErrNotFound.Code) {
			return apperr.ErrInvalidReferrer
		}
		return mapError(err)
	}
	if referrer == nil {
		return apperr.ErrInvalidReferrer
	}

	if err := uc.userRepo.SetReferrer(userID, referrerID); err != nil {
		return mapError(err)
	}

	if err := uc.userRepo.UpdatePoints(referrerID, uc.referralReward); err != nil {
		return mapError(err)
	}

	return nil
}

func (uc *UserUsecase) GetLeaderboard(limit int) ([]models.LeaderboardItemDTO, error) {
	if limit <= 0 {
		limit = 10
	}
	list, err := uc.userRepo.GetLeaderboard(limit)
	if err != nil {
		return nil, mapError(err)
	}
	return list, nil
}

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*apperr.AppError); ok {
		return err
	}
	return apperr.ErrInternal
}

func isCode(err error, code string) bool {
	if e, ok := err.(*apperr.AppError); ok {
		return e.Code == code
	}
	return false
}
