CREATE TABLE IF NOT EXISTS book_covers (
    book_id INTEGER PRIMARY KEY
        REFERENCES books(id) ON DELETE CASCADE,
    image_data BYTEA NOT NULL
);
