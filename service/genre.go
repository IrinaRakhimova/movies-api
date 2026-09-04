package service

import (
	"context"
	"fmt"
	"strings"

	"movies/apperror"
	"movies/model"
	"movies/repository"
)

type GenreService struct {
	Repo *repository.GenreRepo
}

func (s *GenreService) GetAllGenres(ctx context.Context, page, size int) (model.GenrePage, error) {
	if page < 0 {
		return model.GenrePage{}, apperror.ErrInvalidInput
	}
	if size < 1 || size > 100 {
		return model.GenrePage{}, apperror.ErrInvalidInput
	}

	offset := page * size

	genres, err := s.Repo.GetAllGenres(ctx, size, offset)
	if err != nil {
		return model.GenrePage{}, err
	}

	total, err := s.Repo.CountGenres(ctx)
	if err != nil {
		return model.GenrePage{}, err
	}

	return model.GenrePage{
		Data:  genres,
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

func (s *GenreService) GetGenreByID(ctx context.Context, id int) (model.Genre, error) {
	return s.Repo.GetGenreByID(ctx, id)
}

func (s *GenreService) CreateGenre(ctx context.Context, input model.CreateGenreInput) (model.Genre, error) {
	name := strings.TrimSpace(input.Name)

	if name == "" {
		return model.Genre{}, fmt.Errorf(
			"%w: genre name cannot be blank",
			apperror.ErrInvalidInput,
		)
	}

	return s.Repo.CreateGenre(ctx, model.Genre{Name: name})
}

func (s *GenreService) UpdateGenre(ctx context.Context, id int, input model.UpdateGenreInput) (model.Genre, error) {
	if input.ID != nil {
		return model.Genre{}, fmt.Errorf(
			"%w: genre id cannot be changed",
			apperror.ErrInvalidInput,
		)
	}

	if input.Name == nil {
		return model.Genre{}, fmt.Errorf(
			"%w: update contains no fields",
			apperror.ErrInvalidInput,
		)
	}

	genre, err := s.Repo.GetGenreByID(ctx, id)
	if err != nil {
		return model.Genre{}, err
	}

	name := strings.TrimSpace(*input.Name)
	if name == "" {
		return model.Genre{}, fmt.Errorf(
			"%w: genre name cannot be blank",
			apperror.ErrInvalidInput,
		)
	}
	genre.Name = name

	return s.Repo.UpdateGenre(ctx, genre)
}

func (s *GenreService) DeleteGenreService(ctx context.Context, id int, force bool) error {
	genre, err := s.Repo.GetGenreByID(ctx, id)
	if err != nil {
		return err
	}

	if force {
		return s.Repo.ForceDelete(ctx, id)
	}

	movieCount, err := s.Repo.CountMoviesForGenre(ctx, id)
	if err != nil {
		return err
	}

	if movieCount > 0 {
		return apperror.AssociationError{
			Resource:        "genre",
			ResourceName:    genre.Name,
			RelatedResource: "movie",
			Count:           movieCount,
		}
	}

	return s.Repo.DeleteGenre(ctx, id)
}
