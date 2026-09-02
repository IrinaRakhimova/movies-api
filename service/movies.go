package service

import (
	"context"
	"fmt"
	"math"
	"strings"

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
		return nil, ErrInvalidInput
	}
	if err := s.validateMovieAssociations(ctx, m.GenreIDs, m.ActorIDs); err != nil {
		return nil, err
	}
	id, err := s.Repo.Create(ctx, m)
	if err != nil {
		return nil, err
	}
	return s.Repo.GetByID(ctx, id)
}

func (s *MovieService) GetMovie(ctx context.Context, id int64) (*model.MovieResponse, error) {
	return s.Repo.GetByID(ctx, id)
}

func (s *MovieService) ListMovies(ctx context.Context, genreID, actorID, year int64, searchTitle string, page, size int) (*model.PaginatedMoviesResponse, error) {
	if page < 0 {
		page = 0
	}
	if size <= 0 {
		size = 10
	}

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

func (s *MovieService) UpdateMovie(ctx context.Context, id int64, input *model.UpdateMovieInput) (*model.MovieResponse, error) {
	if input.Title == nil && input.ReleaseYear == nil && input.Duration == nil && input.GenreIDs == nil && input.ActorIDs == nil {
		return nil, fmt.Errorf("%w: update contains no fields", ErrInvalidInput)
	}
	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		return nil, fmt.Errorf("%w: movie title cannot be blank", ErrInvalidInput)
	}
	if input.ReleaseYear != nil && *input.ReleaseYear <= 0 {
		return nil, fmt.Errorf("%w: release year must be positive", ErrInvalidInput)
	}
	if input.Duration != nil && *input.Duration <= 0 {
		return nil, fmt.Errorf("%w: duration must be positive", ErrInvalidInput)
	}
	if input.GenreIDs != nil {
		if err := s.validateGenreIDs(ctx, *input.GenreIDs); err != nil {
			return nil, err
		}
	}
	if input.ActorIDs != nil {
		if err := s.validateActorIDs(ctx, *input.ActorIDs); err != nil {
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

func (s *MovieService) DeleteMovie(ctx context.Context, id int64) error {
	if _, err := s.GetMovie(ctx, id); err != nil {
		return err
	}
	return s.Repo.Delete(ctx, id)
}

func (s *MovieService) GetActorsByMovieID(ctx context.Context, movieID int64) ([]model.Actor, error) {
	if _, err := s.GetMovie(ctx, movieID); err != nil {
		return nil, err
	}
	return s.Repo.GetActorsByMovieID(ctx, movieID)
}

func (s *MovieService) validateMovieAssociations(ctx context.Context, genreIDs, actorIDs []int) error {
	if err := s.validateGenreIDs(ctx, genreIDs); err != nil {
		return err
	}
	return s.validateActorIDs(ctx, actorIDs)
}

func (s *MovieService) validateGenreIDs(ctx context.Context, ids []int) error {
	if err := validateAssociationIDs(ids, "genre"); err != nil {
		return err
	}

	for _, id := range ids {
		exists, err := s.Repo.GenreExists(ctx, id)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: genre ID %d does not exist", ErrInvalidInput, id)
		}
	}
	return nil
}

func (s *MovieService) validateActorIDs(ctx context.Context, ids []int) error {
	if err := validateAssociationIDs(ids, "actor"); err != nil {
		return err
	}

	for _, id := range ids {
		exists, err := s.Repo.ActorExists(ctx, id)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: actor ID %d does not exist", ErrInvalidInput, id)
		}
	}
	return nil
}
