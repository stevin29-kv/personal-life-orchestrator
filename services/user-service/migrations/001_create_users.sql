-- Phase 1: User Service Schema
-- Simple schema for MVP

-- Create ENUM type for energy level (matches proto/common/common.proto EnergyLevel enum)
-- 0: ENERGY_UNSPECIFIED, 1: LOW_ENERGY, 2: NORMAL_ENERGY, 3: HIGH_ENERGY
CREATE TYPE energy_level AS ENUM (
    'ENERGY_UNSPECIFIED',
    'LOW_ENERGY',
    'NORMAL_ENERGY',
    'HIGH_ENERGY'
);

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    timezone TEXT NOT NULL DEFAULT 'UTC',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_preferences (
    user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    working_hours_start INTEGER DEFAULT 9,
    working_hours_end INTEGER DEFAULT 17,
    preferred_energy energy_level DEFAULT 'NORMAL_ENERGY',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
