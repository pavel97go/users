package models

import "time"

type User struct {
	ID         int64     `db:"id" json:"id"`
	Username   string    `db:"username" json:"username"`
	Points     int64     `db:"points" json:"points"`
	ReferrerID *int64    `db:"referrer_id" json:"referrer_id,omitempty"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

type Task struct {
	ID          int64  `db:"id" json:"id"`
	Code        string `db:"code" json:"code"`
	Description string `db:"description" json:"description"`
	Reward      int64  `db:"reward" json:"reward"`
}

type UserTask struct {
	ID          int64     `db:"id" json:"id"`
	UserID      int64     `db:"user_id" json:"user_id"`
	TaskID      int64     `db:"task_id" json:"task_id"`
	CompletedAt time.Time `db:"completed_at" json:"completed_at"`
}

type UserStatusDTO struct {
	User           *User  `json:"user"`
	CompletedTasks []Task `json:"completed_tasks"`
}

type LeaderboardItemDTO struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Points   int64  `json:"points"`
}
