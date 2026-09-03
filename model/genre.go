package model

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CreateGenreInput struct {
	Name string `json:"name"`
}

type UpdateGenreInput struct {
	ID   *int    `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type GenrePage struct {
	Data  []Genre `json:"data"`
	Page  int     `json:"page"`
	Size  int     `json:"size"`
	Total int     `json:"total"`
}
