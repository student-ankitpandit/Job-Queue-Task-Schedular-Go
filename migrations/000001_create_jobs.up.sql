CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    type TEXT NOT NULL,
    priority TEXT NOT NULL CHECK (priority IN ('low', 'medium', 'high')),
    max_retries INTEGER NOT NULL CHECK (max_retries > 0),
    current_retries INTEGER NOT NULL DEFAULT 0 CHECK (current_retries >= 0),
    job_status TEXT NOT NULL CHECK (job_status IN (
        'pending',
        'in_progress',
        'completed',
        'failed',
        'delayed'
    )),
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
