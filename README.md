# Movie Database API

A REST API for managing movies, genres, and actors. It is written in Go and stores data in SQLite using raw SQL and `database/sql`.

Movies can have multiple genres and actors. Actors and genres can also be connected to multiple movies.

## Requirements

- Go 1.25 or newer
- A C compiler such as GCC, required by `github.com/mattn/go-sqlite3`

## Setup

Clone the repository and enter the project directory:

```bash
git clone <repository-url>
cd movies-api
```

Download the Go dependency:

```bash
go mod download
```

Add the included sample data:

```bash
go run . --seed
```

The seed command is safe to run more than once. It creates sample genres, movies, actors, and their relationships.

Start the API:

```bash
go run .
```

The server runs at `http://localhost:8080`. The SQLite database is stored in `my.db`, and the tables are created automatically from `schema.sql`.

## API endpoints

### Genres

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/genres` | Create a genre |
| GET | `/api/genres` | Get all genres |
| GET | `/api/genres/{id}` | Get a genre by ID |
| PATCH | `/api/genres/{id}` | Update a genre |
| DELETE | `/api/genres/{id}` | Delete a genre |

Example request body:

```json
{
  "name": "Adventure"
}
```

### Actors

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/actors` | Create an actor |
| GET | `/api/actors` | Get all actors |
| GET | `/api/actors/{id}` | Get an actor by ID |
| PATCH | `/api/actors/{id}` | Update an actor or their movies |
| DELETE | `/api/actors/{id}` | Delete an actor |

Actor birth dates must use the `YYYY-MM-DD` format.

```json
{
  "name": "Tom Hanks",
  "birthDate": "1956-07-09"
}
```

An actor's movie relationships can be replaced with PATCH:

```json
{
  "movieIds": [1, 2]
}
```

### Movies

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/movies` | Create a movie with genres and actors |
| GET | `/api/movies` | Get all movies |
| GET | `/api/movies/{id}` | Get a movie by ID |
| PATCH | `/api/movies/{id}` | Partially update a movie |
| DELETE | `/api/movies/{id}` | Delete a movie |
| GET | `/api/movies/{id}/actors` | Get all actors in a movie |
| GET | `/api/movies/search?title={title}` | Search movies by title |

Create a movie and its relationships in one request:

```json
{
  "title": "The Matrix",
  "releaseYear": 1999,
  "duration": 136,
  "genreIds": [1, 2],
  "actorIds": [1, 2]
}
```

PATCH accepts only the fields that need to change. Supplying `genreIds` or `actorIds` replaces that relationship list.

```json
{
  "duration": 140,
  "actorIds": [1, 3]
}
```

## Filtering, search, and pagination

Movies can be filtered using query parameters:

```text
GET /api/movies?genre=1
GET /api/movies?year=1999
GET /api/movies?actor=1
```

Actor names and movie titles use case-insensitive partial matching:

```text
GET /api/actors?name=tom
GET /api/movies/search?title=matrix
```

List endpoints support zero-based pagination with `page` and `size`:

```text
GET /api/movies?page=0&size=10
GET /api/actors?page=0&size=10
GET /api/genres?page=0&size=5
```

## Deleting related records

Genres and actors cannot normally be deleted while they are connected to movies. This protects relationship data.

Use `force=true` to remove the relationships and delete the record:

```text
DELETE /api/genres/1?force=true
DELETE /api/actors/1?force=true
```

Successful deletion returns `204 No Content`.

## Error responses

The API uses standard HTTP status codes:

- `200 OK` for successful GET and PATCH requests
- `201 Created` after creating a record
- `204 No Content` after deleting a record
- `400 Bad Request` for invalid input
- `404 Not Found` when a record does not exist
- `500 Internal Server Error` for unexpected database or server errors

## Project structure

```text
handler/       HTTP request and response handling
model/         API data structures
repository/    Raw SQL and database access
service/       Business logic and validation
postman/       Postman API collection
schema.sql     Database tables and indexes
seed.sql       Reproducible sample data
main.go        Database, services, routes, and server setup
```

## Testing with Postman

Import the following file into Postman:

```text
postman/Movie Database API.postman_collection.json
```

The collection contains genre, actor, and movie CRUD requests along with filters, pagination, search, relationships, force deletion, and error examples.
