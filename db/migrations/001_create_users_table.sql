-- Create users table
-- This table stores user information with name and date of birth
-- Age is NOT stored and will be calculated dynamically
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add index on name for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_name ON users(name);

-- Add index on dob for age-related queries
CREATE INDEX IF NOT EXISTS idx_users_dob ON users(dob);
