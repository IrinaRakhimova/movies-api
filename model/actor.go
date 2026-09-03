package model

type Actor struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type CreateActorInput struct {
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
}

type UpdateActorInput struct {
	ID        *int    `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	BirthDate *string `json:"birthDate,omitempty"`
	MovieIDs  *[]int  `json:"movieIds,omitempty"`
}

type ActorPage struct {
	Data  []Actor `json:"data"`
	Page  int     `json:"page"`
	Size  int     `json:"size"`
	Total int     `json:"total"`
}
