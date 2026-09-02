package service

import (
	"context"
	"fmt"
	"strings"

	"movies/model"
	"movies/repository"
)

type GenreService struct {
	Repo         *repository.GenreRepo
	MovieService *MovieService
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

func (s *GenreService) GetMoviesByGenreID(
	ctx context.Context,
	genreID int,
	page int,
	size int,
) (*model.PaginatedMoviesResponse, error) {
	if _, err := s.Repo.GetGenreByID(genreID); err != nil {
		return nil, err
	}
	return s.MovieService.ListMovies(ctx, int64(genreID), 0, 0, "", page, size)
}

func (s *GenreService) CreateGenre(input model.CreateGenreInput) (model.Genre, error) {
	name := strings.TrimSpace(input.Name)

	if name == "" {
		return model.Genre{}, fmt.Errorf(
			"%w: genre name cannot be blank",
			ErrInvalidInput,
		)
	}

	return s.Repo.CreateGenre(model.Genre{Name: name})
}

func (s *GenreService) CountGenres() (int, error) {
	return s.Repo.CountGenres()
}

func (s *GenreService) UpdateGenre(id int, input model.UpdateGenreInput) (model.Genre, error) {
	if input.ID != nil {
		return model.Genre{}, fmt.Errorf(
			"%w: genre id cannot be changed",
			ErrInvalidInput,
		)
	}

	if input.Name == nil {
		return model.Genre{}, fmt.Errorf(
			"%w: update contains no fields",
			ErrInvalidInput,
		)
	}

	genre, err := s.Repo.GetGenreByID(id)
	if err != nil {
		return model.Genre{}, err
	}

	name := strings.TrimSpace(*input.Name)
	if name == "" {
		return model.Genre{}, fmt.Errorf(
			"%w: genre name cannot be blank",
			ErrInvalidInput,
		)
	}
	genre.Name = name

	return s.Repo.UpdateGenre(genre)
}

func (s *GenreService) DeleteGenreService(id int, force bool) error {
	genre, err := s.Repo.GetGenreByID(id)
	if err != nil {
		return err
	}

	if force {
		return s.Repo.ForceDelete(id)
	}

	movieCount, err := s.Repo.CountMoviesForGenre(id)
	if err != nil {
		return err
	}

	if movieCount > 0 {
		return GenreHasMoviesError{
			Resource:        "genre",
			ResourceName:    genre.Name,
			RelatedResource: "movie",
			Count:           movieCount,
		}
	}

	return s.Repo.DeleteGenre(id)
}
