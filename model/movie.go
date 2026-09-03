package model

type Movie struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	ReleaseYear int    `json:"releaseYear"`
	Duration    int    `json:"duration"`
	GenreIDs    []int  `json:"genreIds,omitempty"`
	ActorIDs    []int  `json:"actorIds,omitempty"`
}

type MovieResponse struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	ReleaseYear int     `json:"releaseYear"`
	Duration    int     `json:"duration"`
	Genres      []Genre `json:"genres,omitempty"`
	Actors      []Actor `json:"actors,omitempty"`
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
