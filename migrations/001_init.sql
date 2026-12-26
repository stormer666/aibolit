CREATE TABLE IF NOT EXISTS schedules(
    id INTEGER PRIMARY KEY, 
    user_id TEXT NOT NULL,
    pill_name TEXT NOT NULL,
    regularity INTEGER NOT NULL,
    duration INTEGER NOT NULL,
    start_date TEXT NOT NULL
);