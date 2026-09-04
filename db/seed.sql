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
    ('Animation'),
    ('Romance'),
    ('Sci-fi'),
    ('Horror'),
    ('Children');


WITH seed(name, birth_date) AS (VALUES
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
)
INSERT INTO actors (name, birth_date)
SELECT seed.name, seed.birth_date
FROM seed
WHERE NOT EXISTS (
    SELECT 1 FROM actors
    WHERE actors.name = seed.name
      AND actors.birth_date = seed.birth_date
);

WITH seed(title, release_year, duration) AS (VALUES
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
)
INSERT INTO movies (title, release_year, duration)
SELECT seed.title, seed.release_year, seed.duration
FROM seed
WHERE NOT EXISTS (
    SELECT 1 FROM movies
    WHERE movies.title = seed.title
      AND movies.release_year = seed.release_year
);

WITH pairs(movie_title, movie_year, genre_name) AS (VALUES
    ('The Matrix', 1999, 'Action'), ('The Matrix', 1999, 'Sci-fi'), ('The Matrix', 1999, 'Thriller'),
    ('Inception', 2010, 'Action'), ('Inception', 2010, 'Sci-fi'), ('Inception', 2010, 'Thriller'),
    ('Jurassic Park', 1993, 'Action'), ('Jurassic Park', 1993, 'Children'),
    ('Toy Story', 1995, 'Animation'), ('Toy Story', 1995, 'Comedy'), ('Toy Story', 1995, 'Children'),
    ('Spirited Away', 2001, 'Animation'), ('Spirited Away', 2001, 'Children'),
    ('The Dark Knight', 2008, 'Action'), ('The Dark Knight', 2008, 'Drama'), ('The Dark Knight', 2008, 'Thriller'),
    ('Get Out', 2017, 'Horror'), ('Get Out', 2017, 'Thriller'),
    ('Blade Runner', 1982, 'Sci-fi'), ('Blade Runner', 1982, 'Thriller'), ('Blade Runner', 1982, 'Drama'),
    ('Casablanca', 1942, 'Drama'), ('Casablanca', 1942, 'Romance'),
    ('Parasite', 2019, 'Drama'), ('Parasite', 2019, 'Thriller'),
    ('Back to the Future', 1985, 'Sci-fi'), ('Back to the Future', 1985, 'Comedy'), ('Back to the Future', 1985, 'Children'),
    ('Alien', 1979, 'Horror'), ('Alien', 1979, 'Sci-fi'),
    ('The Avengers', 2012, 'Action'), ('The Avengers', 2012, 'Sci-fi'),
    ('The Princess Bride', 1987, 'Romance'), ('The Princess Bride', 1987, 'Comedy'),
    ('Mad Max: Fury Road', 2015, 'Action'), ('Mad Max: Fury Road', 2015, 'Thriller'),
    ('Everything Everywhere All at Once', 2022, 'Action'), ('Everything Everywhere All at Once', 2022, 'Comedy'),
    ('The Godfather', 1972, 'Drama'),
    ('Pan''s Labyrinth', 2006, 'Horror'), ('Pan''s Labyrinth', 2006, 'Drama'),
    ('Children of Men', 2006, 'Sci-fi'), ('Children of Men', 2006, 'Thriller'),
    ('When Harry Met Sally', 1989, 'Romance'), ('When Harry Met Sally', 1989, 'Comedy'),
    ('Forrest Gump', 1994, 'Drama'), ('Forrest Gump', 1994, 'Comedy'),
    ('Star Wars', 1977, 'Action'), ('Star Wars', 1977, 'Sci-fi'), ('Star Wars', 1977, 'Children')
)
INSERT OR IGNORE INTO movie_genres (movie_id, genre_id)
SELECT m.id, g.id
FROM pairs p
JOIN movies m ON m.title = p.movie_title
             AND m.release_year = p.movie_year
JOIN genres g ON g.name = p.genre_name;

WITH pairs(movie_title, movie_year, actor_name, actor_birth_date) AS (VALUES
    ('The Matrix', 1999, 'Keanu Reeves', '1964-09-02'),
    ('The Matrix', 1999, 'Carrie-Anne Moss', '1967-08-21'),
    ('Inception', 2010, 'Leonardo DiCaprio', '1974-11-11'),
    ('Inception', 2010, 'Joseph Gordon-Levitt', '1981-02-17'),
    ('Jurassic Park', 1993, 'Sam Neill', '1947-09-14'),
    ('Toy Story', 1995, 'Tom Hanks', '1956-07-09'),
    ('Toy Story', 1995, 'Tim Allen', '1953-06-13'),
    ('The Dark Knight', 2008, 'Christian Bale', '1974-01-30'),
    ('The Dark Knight', 2008, 'Joseph Gordon-Levitt', '1981-02-17'),
    ('Get Out', 2017, 'Daniel Kaluuya', '1989-02-24'),
    ('Alien', 1979, 'Sigourney Weaver', '1949-10-08'),
    ('Blade Runner', 1982, 'Harrison Ford', '1942-07-13'),
    ('Casablanca', 1942, 'Humphrey Bogart', '1899-12-25'),
    ('Parasite', 2019, 'Song Kang-ho', '1967-01-17'),
    ('Back to the Future', 1985, 'Michael J. Fox', '1961-06-09'),
    ('Mad Max: Fury Road', 2015, 'Charlize Theron', '1975-08-07'),
    ('Forrest Gump', 1994, 'Tom Hanks', '1956-07-09'),
    ('Star Wars', 1977, 'Harrison Ford', '1942-07-13'),
    ('The Avengers', 2012, 'Tom Hanks', '1956-07-09'),
    ('Everything Everywhere All at Once', 2022, 'Keanu Reeves', '1964-09-02'),
    ('The Godfather', 1972, 'Leonardo DiCaprio', '1974-11-11'),
    ('Pan''s Labyrinth', 2006, 'Daniel Kaluuya', '1989-02-24'),
    ('Children of Men', 2006, 'Christian Bale', '1974-01-30'),
    ('When Harry Met Sally', 1989, 'Carrie-Anne Moss', '1967-08-21'),
    ('The Princess Bride', 1987, 'Charlize Theron', '1975-08-07'),
    ('Spirited Away', 2001, 'Tim Allen', '1953-06-13')
)
INSERT OR IGNORE INTO movie_actors (movie_id, actor_id)
SELECT m.id, a.id
FROM pairs p
JOIN movies m ON m.title = p.movie_title
             AND m.release_year = p.movie_year
JOIN actors a ON a.name = p.actor_name
             AND a.birth_date = p.actor_birth_date;

COMMIT;
