package model

type Movie struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	ReleaseYear int     `json:"releaseYear"`
	Duration    int     `json:"duration"`
	GenreIDs    []int   `json:"genreIds"`
	ActorIDs    []int   `json:"actorIds"`
}

type MovieResponse struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	ReleaseYear int     `json:"releaseYear"`
	Duration    int     `json:"duration"`
	Genres      []Genre `json:"genres"`
	Actors      []Actor `json:"actors"`
}

type UpdateMovieInput struct {
	Title       *string `json:"title"`
	ReleaseYear *int    `json:"releaseYear"`
	Duration    *int    `json:"duration"`
	GenreIDs    *[]int  `json:"genreIds"`
	ActorIDs    *[]int  `json:"actorIds"`
}

type PaginatedMoviesResponse struct {
	Data       []MovieResponse `json:"data"`
	Page       int             `json:"page"`
	Size       int             `json:"size"`
	TotalItems int             `json:"totalItems"`
	TotalPages int             `json:"totalPages"`
}