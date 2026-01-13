-- Phase 1: Task Service Schema

-- Create ENUM type for effort level (matches proto/common/common.proto EffortLevel enum)
-- 0: EFFORT_UNSPECIFIED, 1: LOW_EFFORT, 2: MEDIUM_EFFORT, 3: HIGH_EFFORT
CREATE TYPE effort_level AS ENUM (
    'EFFORT_UNSPECIFIED',
    'LOW_EFFORT',
    'MEDIUM_EFFORT',
    'HIGH_EFFORT'
);

-- Create ENUM type for task status (matches proto/task/task.proto TaskStatus enum)
-- 0: TASK_STATUS_UNSPECIFIED, 1: PENDING, 2: COMPLETED, 3: SNOOZED
CREATE TYPE task_status AS ENUM (
    'TASK_STATUS_UNSPECIFIED',
    'PENDING',
    'COMPLETED',
    'SNOOZED'
);

CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    effort effort_level NOT NULL DEFAULT 'MEDIUM_EFFORT',
    due_at_unix INTEGER,      -- Unix timestamp, NULL if no due date
    status task_status DEFAULT 'PENDING',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_tasks_user_status ON tasks(user_id, status);
