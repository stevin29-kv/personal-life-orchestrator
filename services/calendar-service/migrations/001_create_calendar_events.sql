-- Phase 1: Calendar Service Schema

-- Create ENUM type for event type (matches proto/calendar/calendar.proto EventType enum)
-- 0: EVENT_TYPE_UNSPECIFIED, 1: MEETING, 2: PERSONAL, 3: BLOCKED
CREATE TYPE event_type AS ENUM (
    'EVENT_TYPE_UNSPECIFIED',
    'MEETING',
    'PERSONAL',
    'BLOCKED'
);

CREATE TABLE IF NOT EXISTS calendar_events (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    start_unix INTEGER NOT NULL,
    end_unix INTEGER NOT NULL,
    type event_type NOT NULL DEFAULT 'PERSONAL',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_events_user_time ON calendar_events(user_id, start_unix, end_unix);
