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
    FOREIGN KEY (movie_id) REFERENCES movies(id),
    FOREIGN KEY (genre_id) REFERENCES genres(id)
);

CREATE TABLE IF NOT EXISTS movie_actors (
    movie_id INTEGER NOT NULL,
    actor_id INTEGER NOT NULL,
    PRIMARY KEY (movie_id, actor_id),
    FOREIGN KEY (movie_id) REFERENCES movies(id),
    FOREIGN KEY (actor_id) REFERENCES actors(id)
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


-- SAMPLE DATA

-- Genres
INSERT OR IGNORE INTO genres (id, name) VALUES
    (1, 'Action'),
    (2, 'Drama'),
    (3, 'Comedy'),
    (4, 'Science Fiction'),
    (5, 'Thriller');

-- Actors
INSERT OR IGNORE INTO actors (id, name, birth_date) VALUES
    (1, 'Keanu Reeves', '1964-09-02'),
    (2, 'Laurence Fishburne', '1961-07-30'),
    (3, 'Leonardo DiCaprio', '1974-11-11'),
    (4, 'Joseph Gordon-Levitt', '1981-02-17'),
    (5, 'Tom Hanks', '1956-07-09'),
    (6, 'Robin Wright', '1966-04-08'),
    (7, 'Christian Bale', '1974-01-30'),
    (8, 'Heath Ledger', '1979-04-04'),
    (9, 'Morgan Freeman', '1937-06-01'),
    (10, 'Brad Pitt', '1963-12-18'),
    (11, 'Edward Norton', '1969-08-18'),
    (12, 'Uma Thurman', '1970-04-29'),
    (13, 'John Travolta', '1954-02-18'),
    (14, 'Sigourney Weaver', '1949-10-08'),
    (15, 'Bill Murray', '1950-09-21');

-- Movies
INSERT OR IGNORE INTO movies (id, title, release_year, duration) VALUES
    (1, 'The Matrix', 1999, 136),
    (2, 'Inception', 2010, 148),
    (3, 'Forrest Gump', 1994, 142),
    (4, 'The Dark Knight', 2008, 152),
    (5, 'Fight Club', 1999, 139),
    (6, 'Pulp Fiction', 1994, 154),
    (7, 'Alien', 1979, 117),
    (8, 'Ghostbusters', 1984, 105),
    (9, 'Speed', 1994, 116),
    (10, 'The Departed', 2006, 151),
    (11, 'Cast Away', 2000, 143),
    (12, 'Interstellar', 2014, 169),
    (13, 'The Prestige', 2006, 130),
    (14, 'Seven', 1995, 127),
    (15, 'Once Upon a Time in Hollywood', 2019, 161),
    (16, 'Kill Bill', 2003, 111),
    (17, 'The Truman Show', 1998, 103),
    (18, 'Blade Runner 2049', 2017, 164),
    (19, 'The Martian', 2015, 144),
    (20, 'Joker', 2019, 122);

-- Movie-to-genre relationships
INSERT OR IGNORE INTO movie_genres (movie_id, genre_id) VALUES
    (1, 1), (1, 4),
    (2, 1), (2, 4), (2, 5),
    (3, 2), (3, 3),
    (4, 1), (4, 2), (4, 5),
    (5, 2), (5, 5),
    (6, 2), (6, 5),
    (7, 4), (7, 5),
    (8, 3), (8, 4),
    (9, 1), (9, 5),
    (10, 2), (10, 5),
    (11, 2),
    (12, 2), (12, 4),
    (13, 2), (13, 5),
    (14, 2), (14, 5),
    (15, 2), (15, 3),
    (16, 1), (16, 5),
    (17, 2), (17, 3),
    (18, 2), (18, 4),
    (19, 3), (19, 4),
    (20, 2), (20, 5);

-- Movie-to-actor relationships
INSERT OR IGNORE INTO movie_actors (movie_id, actor_id) VALUES
    (1, 1), (1, 2),
    (2, 3), (2, 4),
    (3, 5), (3, 6),
    (4, 7), (4, 8), (4, 9),
    (5, 10), (5, 11),
    (6, 12), (6, 13),
    (7, 14),
    (8, 15),
    (9, 1),
    (10, 3),
    (11, 5),
    (12, 7),
    (13, 7),
    (14, 9), (14, 10),
    (15, 3), (15, 10),
    (16, 12),
    (17, 15),
    (18, 4),
    (19, 14),
    (20, 8);