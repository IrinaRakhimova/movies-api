package service

import (
	"context"
	"fmt"
	"math"
	"strings"

	"movies/apperror"
	"movies/model"
	"movies/repository"
)

type MovieService struct {
	Repo *repository.MovieRepo
}

func NewMovieService(repo *repository.MovieRepo) *MovieService {
	return &MovieService{Repo: repo}
}

func (s *MovieService) CreateMovie(ctx context.Context, m *model.Movie) (*model.MovieResponse, error) {
	if strings.TrimSpace(m.Title) == "" || m.ReleaseYear <= 0 || m.Duration <= 0 {
		return nil, apperror.ErrInvalidInput
	}

	if err := validateAssociationIDs(m.GenreIDs, "genre"); err != nil {
		return nil, err
	}
	if err := validateAssociationIDs(m.ActorIDs, "actor"); err != nil {
		return nil, err
	}

	id, err := s.Repo.Create(ctx, m)
	if err != nil {
		return nil, err
	}
	return s.Repo.GetByID(ctx, id)
}

func (s *MovieService) GetMovie(ctx context.Context, id int) (*model.MovieResponse, error) {
	return s.Repo.GetByID(ctx, id)
}

func (s *MovieService) ListMovies(ctx context.Context, genreID, actorID, year int, searchTitle string, page, size int) (*model.PaginatedMoviesResponse, error) {
	movies, totalItems, err := s.Repo.List(ctx, genreID, actorID, year, searchTitle, page, size)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(size)))

	return &model.PaginatedMoviesResponse{
		Data:       movies,
		Page:       page,
		Size:       size,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}

func (s *MovieService) UpdateMovie(ctx context.Context, id int, input *model.UpdateMovieInput) (*model.MovieResponse, error) {
	if input.Title == nil && input.ReleaseYear == nil && input.Duration == nil && input.GenreIDs == nil && input.ActorIDs == nil {
		return nil, fmt.Errorf("%w: update contains no fields", apperror.ErrInvalidInput)
	}
	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		return nil, fmt.Errorf("%w: movie title cannot be blank", apperror.ErrInvalidInput)
	}
	if input.ReleaseYear != nil && *input.ReleaseYear <= 0 {
		return nil, fmt.Errorf("%w: release year must be positive", apperror.ErrInvalidInput)
	}
	if input.Duration != nil && *input.Duration <= 0 {
		return nil, fmt.Errorf("%w: duration must be positive", apperror.ErrInvalidInput)
	}

	if input.GenreIDs != nil {
		if err := validateAssociationIDs(*input.GenreIDs, "genre"); err != nil {
			return nil, err
		}
	}

	if input.ActorIDs != nil {
		if err := validateAssociationIDs(*input.ActorIDs, "actor"); err != nil {
			return nil, err
		}
	}

	if _, err := s.GetMovie(ctx, id); err != nil {
		return nil, err
	}
	if err := s.Repo.Update(ctx, id, input); err != nil {
		return nil, err
	}
	return s.Repo.GetByID(ctx, id)
}

func (s *MovieService) DeleteMovie(ctx context.Context, id int) error {
	if _, err := s.GetMovie(ctx, id); err != nil {
		return err
	}
	return s.Repo.Delete(ctx, id)
}

func (s *MovieService) GetActorsByMovieID(ctx context.Context, movieID int) ([]model.Actor, error) {
	if _, err := s.GetMovie(ctx, movieID); err != nil {
		return nil, err
	}
	return s.Repo.GetActorsByMovieID(ctx, movieID)
}
