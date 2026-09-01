package service

import (
	"fmt"

	"movies/model"
	"movies/repository"
)

type GenreService struct {
	Repo *repository.GenreRepo
}

func (s *GenreService) GetAllGenres(limit, offset int) ([]model.Genre, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: size must be positive", ErrInvalidInput)
	}
	if offset < 0 {
		return nil, fmt.Errorf("%w: offset cannot be negative", ErrInvalidInput)
	}
	return s.Repo.GetAllGenres(limit, offset)
}

func (s *GenreService) GetGenreByID(id int) (model.Genre, error) {
	return s.Repo.GetGenreByID(id)
}

func (s *GenreService) CreateGenre(genre model.Genre) (model.Genre, error) {
	if genre.Name == "" {
		return model.Genre{}, fmt.Errorf("%w: genre name cannot be blank", ErrInvalidInput)
	}
	return s.Repo.CreateGenre(genre)
}

func (s *GenreService) CountGenres() (int, error) {
	return s.Repo.CountGenres()
}

func (s *GenreService) UpdateGenre(genre model.Genre) (model.Genre, error) {
	if genre.Name == "" {
		return model.Genre{}, fmt.Errorf("%w: genre name cannot be blank", ErrInvalidInput)
	}
	return s.Repo.UpdateGenre(genre)
}

func (s *GenreService) DeleteGenre(id int) error {
	return s.Repo.DeleteGenre(id)
}

func (s *GenreService) ForceDelete(id int) error {
	return s.Repo.ForceDelete(id)
}
