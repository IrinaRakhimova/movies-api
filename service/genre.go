package service

import (
	"fmt"
	"movies/model"
	"movies/repository"
)

type GenreService struct {
	Repo *repository.GenreRepo
}

func (s *GenreService) GetAllGenres(limit int, offset int) ([]model.Genre, int, error) {
	genres, err := s.Repo.GetAllGenres(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.Repo.CountGenres()
	if err != nil {
		return nil, 0, err
	}

	return genres, total, nil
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

func (s *GenreService) UpdateGenre(genre model.Genre) (model.Genre, error) {
	if genre.Name == "" {
		return model.Genre{}, fmt.Errorf("%w: genre name cannot be blank", ErrInvalidInput)
	}

	return s.Repo.UpdateGenre(genre)
}

func (s *GenreService) DeleteGenre(id int, force bool) error {
	if force {
		return s.Repo.ForceDelete(id)
	}

	return s.Repo.DeleteGenre(id)
}
