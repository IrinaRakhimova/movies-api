-- Reproducible demonstration data for the movie API.
-- Records are identified by their natural display fields rather than fixed IDs,
-- allowing this script to seed both new and partially populated databases.
PRAGMA foreign_keys = ON;
BEGIN TRANSACTION;

INSERT OR IGNORE INTO genres (name) VALUES
    ('Action'),
    ('Drama'),
    ('Comedy'),
    ('Thriller'),
    ('Animation');
    ('Romance');
    ('Sci-fi');
    ('Horror');
    ('Children');


INSERT INTO actors (name, birth_date)
SELECT column1, column2
FROM (VALUES
    ('Keanu Reeves', '1964-09-02'),
    ('Carrie-Anne Moss', '1967-08-21'),
    ('Leonardo DiCaprio', '1974-11-11'),
    ('Joseph Gordon-Levitt', '1981-02-17'),
    ('Sam Neill', '1947-09-14'),
    ('Tom Hanks', '1956-07-09'),
    ('Tim Allen', '1953-06-13'),
    ('Christian Bale', '1974-01-30'),
    ('Daniel Kaluuya', '1989-02-24'),
    ('Sigourney Weaver', '1949-10-08'),
    ('Harrison Ford', '1942-07-13'),
    ('Humphrey Bogart', '1899-12-25'),
    ('Song Kang-ho', '1967-01-17'),
    ('Michael J. Fox', '1961-06-09'),
    ('Charlize Theron', '1975-08-07')
) AS seed
WHERE NOT EXISTS (
    SELECT 1 FROM actors
    WHERE actors.name = seed.column1
      AND actors.birth_date = seed.column2
);

INSERT INTO movies (title, release_year, duration)
SELECT column1, column2, column3
FROM (VALUES
    ('The Matrix', 1999, 136),
    ('Inception', 2010, 148),
    ('Jurassic Park', 1993, 127),
    ('Toy Story', 1995, 81),
    ('Spirited Away', 2001, 125),
    ('The Dark Knight', 2008, 152),
    ('Get Out', 2017, 104),
    ('Blade Runner', 1982, 117),
    ('Casablanca', 1942, 102),
    ('Parasite', 2019, 132),
    ('Back to the Future', 1985, 116),
    ('Alien', 1979, 117),
    ('The Avengers', 2012, 143),
    ('The Princess Bride', 1987, 98),
    ('Mad Max: Fury Road', 2015, 120),
    ('Everything Everywhere All at Once', 2022, 139),
    ('The Godfather', 1972, 175),
    ('Pan''s Labyrinth', 2006, 118),
    ('Children of Men', 2006, 109),
    ('When Harry Met Sally', 1989, 95),
    ('Forrest Gump', 1994, 142),
    ('Star Wars', 1977, 121)
) AS seed
WHERE NOT EXISTS (
    SELECT 1 FROM movies
    WHERE movies.title = seed.column1
      AND movies.release_year = seed.column2
);

WITH pairs(movie_title, genre_name) AS (VALUES
    ('The Matrix', 'Action'), ('The Matrix', 'Sci-fi'), ('The Matrix', 'Thriller'),
    ('Inception', 'Action'), ('Inception', 'Sci-fi'), ('Inception', 'Thriller'),
    ('Jurassic Park', 'Action'), ('Jurassic Park', 'Children'),
    ('Toy Story', 'Animation'), ('Toy Story', 'Comedy'), ('Toy Story', 'Children'),
    ('Spirited Away', 'Animation'), ('Spirited Away', 'Children'),
    ('The Dark Knight', 'Action'), ('The Dark Knight', 'Drama'), ('The Dark Knight', 'Thriller'),
    ('Get Out', 'Horror'), ('Get Out', 'Thriller'),
    ('Blade Runner', 'Sci-fi'), ('Blade Runner', 'Thriller'), ('Blade Runner', 'Drama'),
    ('Casablanca', 'Drama'), ('Casablanca', 'Romance'),
    ('Parasite', 'Drama'), ('Parasite', 'Thriller'),
    ('Back to the Future', 'Sci-fi'), ('Back to the Future', 'Comedy'), ('Back to the Future', 'Children'),
    ('Alien', 'Horror'), ('Alien', 'Sci-fi'),
    ('The Avengers', 'Action'), ('The Avengers', 'Sci-fi'),
    ('The Princess Bride', 'Romance'), ('The Princess Bride', 'Comedy'),
    ('Mad Max: Fury Road', 'Action'), ('Mad Max: Fury Road', 'Thriller'),
    ('Everything Everywhere All at Once', 'Action'), ('Everything Everywhere All at Once', 'Comedy'),
    ('The Godfather', 'Drama'),
    ('Pan''s Labyrinth', 'Horror'), ('Pan''s Labyrinth', 'Drama'),
    ('Children of Men', 'Sci-fi'), ('Children of Men', 'Thriller'),
    ('When Harry Met Sally', 'Romance'), ('When Harry Met Sally', 'Comedy'),
    ('Forrest Gump', 'Drama'), ('Forrest Gump', 'Comedy'),
    ('Star Wars', 'Action'), ('Star Wars', 'Sci-fi'), ('Star Wars', 'Children')
)
INSERT OR IGNORE INTO movie_genres (movie_id, genre_id)
SELECT m.id, g.id
FROM pairs p
JOIN movies m ON m.title = p.movie_title
JOIN genres g ON g.name = p.genre_name;

WITH pairs(movie_title, actor_name) AS (VALUES
    ('The Matrix', 'Keanu Reeves'), ('The Matrix', 'Carrie-Anne Moss'),
    ('Inception', 'Leonardo DiCaprio'), ('Inception', 'Joseph Gordon-Levitt'),
    ('Jurassic Park', 'Sam Neill'),
    ('Toy Story', 'Tom Hanks'), ('Toy Story', 'Tim Allen'),
    ('The Dark Knight', 'Christian Bale'), ('The Dark Knight', 'Joseph Gordon-Levitt'),
    ('Get Out', 'Daniel Kaluuya'),
    ('Alien', 'Sigourney Weaver'),
    ('Blade Runner', 'Harrison Ford'),
    ('Casablanca', 'Humphrey Bogart'),
    ('Parasite', 'Song Kang-ho'),
    ('Back to the Future', 'Michael J. Fox'),
    ('Mad Max: Fury Road', 'Charlize Theron'),
    ('Forrest Gump', 'Tom Hanks'),
    ('Star Wars', 'Harrison Ford'),
    ('The Avengers', 'Tom Hanks'),
    ('Everything Everywhere All at Once', 'Keanu Reeves'),
    ('The Godfather', 'Leonardo DiCaprio'),
    ('Pan''s Labyrinth', 'Daniel Kaluuya'),
    ('Children of Men', 'Christian Bale'),
    ('When Harry Met Sally', 'Carrie-Anne Moss'),
    ('The Princess Bride', 'Charlize Theron'),
    ('Spirited Away', 'Tim Allen'),
    -- Associate the two actors already present in the submitted database too.
    ('Forrest Gump', 'Thomas Hanks'),
    ('Back to the Future', 'Tom Tomson')
)
INSERT OR IGNORE INTO movie_actors (movie_id, actor_id)
SELECT m.id, a.id
FROM pairs p
JOIN movies m ON m.title = p.movie_title
JOIN actors a ON a.name = p.actor_name;

COMMIT;
