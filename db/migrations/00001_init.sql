-- +goose Up
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL,
    points BIGINT NOT NULL DEFAULT 0,
    referrer_id BIGINT REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL,
    reward BIGINT NOT NULL CHECK (reward >= 0)
);

CREATE TABLE user_tasks (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, task_id)
);

INSERT INTO tasks (code, description, reward) VALUES
('enter_ref_code',      'Enter referral code',             50),
('subscribe_telegram',  'Subscribe to Telegram channel',  100),
('subscribe_twitter',   'Subscribe to Twitter account',   100),
('daily_login',         'Daily login bonus',               10);

-- +goose Down
DROP TABLE IF EXISTS user_tasks;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS users;