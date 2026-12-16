CREATE TABLE words (
    id             TEXT PRIMARY KEY,
    word           TEXT NOT NULL UNIQUE,
    part_of_speech TEXT NOT NULL CHECK (part_of_speech IN ('noun', 'verb', 'adjective')),
    definition     TEXT NOT NULL,
    level          SMALLINT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX words_part_of_speech_idx ON words (part_of_speech);
