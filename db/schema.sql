-- movies-api schema
-- SQLite requires this pragma per-connection to actually enforce FKs
PRAGMA foreign_keys = ON;

-- ============================================================
-- Core entities
-- ============================================================

CREATE TABLE IF NOT EXISTS genres (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS movies (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    title        TEXT NOT NULL,
    release_year INTEGER NOT NULL,
    duration     INTEGER NOT NULL  -- minutes
);

CREATE TABLE IF NOT EXISTS actors (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    birth_date TEXT NOT NULL  -- ISO 8601: YYYY-MM-DD
);

-- ============================================================
-- Many-to-many junction tables
-- Composite primary key prevents duplicate pairings
-- (e.g. the same movie/genre pair being inserted twice)
-- ============================================================

CREATE TABLE IF NOT EXISTS movie_genres (
    movie_id INTEGER NOT NULL,
    genre_id INTEGER NOT NULL,
    PRIMARY KEY (movie_id, genre_id),
    FOREIGN KEY (movie_id) REFERENCES movies(id) ON DELETE CASCADE,
    FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS movie_actors (
    movie_id INTEGER NOT NULL,
    actor_id INTEGER NOT NULL,
    PRIMARY KEY (movie_id, actor_id),
    FOREIGN KEY (movie_id) REFERENCES movies(id) ON DELETE CASCADE,
    FOREIGN KEY (actor_id) REFERENCES actors(id) ON DELETE CASCADE
);

-- ============================================================
-- Helpful indexes for the filter/search endpoints
-- ============================================================

CREATE INDEX IF NOT EXISTS idx_movies_release_year ON movies(release_year);
CREATE INDEX IF NOT EXISTS idx_movies_title ON movies(title);
CREATE INDEX IF NOT EXISTS idx_actors_name ON actors(name);
CREATE INDEX IF NOT EXISTS idx_movie_genres_genre ON movie_genres(genre_id);
CREATE INDEX IF NOT EXISTS idx_movie_actors_actor ON movie_actors(actor_id);

-- Seed data. OR IGNORE so re-running InitDB against an existing db is a
-- no-op instead of failing on the genres.id primary key.
-- INSERT OR IGNORE INTO genres (id, name)
-- VALUES (1, 'HORROR');
