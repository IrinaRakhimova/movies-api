package service

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"movies/model"
	"movies/repository"
)

var (
	ErrMovieNotFound = errors.New("movie not found")
)

type MovieService struct {
	Repo *repository.MovieRepo
}

func NewMovieService(repo *repository.MovieRepo) *MovieService {
	return &MovieService{Repo: repo}
}

func (s *MovieService) CreateMovie(ctx context.Context, m *model.Movie) (*model.MovieResponse, error) {
	if m.Title == "" || m.ReleaseYear <= 0 || m.Duration <= 0 {
		return nil, ErrInvalidInput
	}
	id, err := s.Repo.Create(ctx, m)
	if err != nil {
		return nil, err
	}
	return s.Repo.GetByID(ctx, id)
}

func (s *MovieService) GetMovie(ctx context.Context, id int64) (*model.MovieResponse, error) {
	movie, err := s.Repo.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMovieNotFound
	}
	return movie, err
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
