-- ask_chunk_vec: the embedding of a chunk, one vector per chunk
CREATE TABLE IF NOT EXISTS ask_chunk_vec (
    chunk_id INTEGER PRIMARY KEY REFERENCES ask_chunk(id) ON DELETE CASCADE,
    vec BLOB NOT NULL
);
