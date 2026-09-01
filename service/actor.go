package service

import (
	"context"
	"fmt"
	"movies/model"
	"movies/repository"
	"strings"
)

type ActorService struct {
	Repo         *repository.ActorRepo
	MovieService *MovieService
}

func (s *ActorService) GetAllActorsService(page int, size int) (model.ActorPage, error) {
	if page < 0 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: page cannot be negative",
			ErrInvalidInput,
		)
	}

	if size < 1 || size > 100 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: size must be between 1 and 100",
			ErrInvalidInput,
		)
	}

	offset := page * size

	actors, err := s.Repo.GetAllActors(size, offset)
	if err != nil {
		return model.ActorPage{}, err
	}

	total, err := s.Repo.CountActors()
	if err != nil {
		return model.ActorPage{}, err
	}

	return model.ActorPage{
		Data:  actors,
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

func (s *ActorService) GetActorByIDService(id int) (model.Actor, error) {
	return s.Repo.GetActorByID(id)
}

func (s *ActorService) GetMoviesByActorIDService(
	ctx context.Context,
	actorID int,
	page int,
	size int,
) (*model.PaginatedMoviesResponse, error) {
	if _, err := s.Repo.GetActorByID(actorID); err != nil {
		return nil, err
	}
	return s.MovieService.ListMovies(ctx, 0, int64(actorID), 0, "", page, size)
}

func (s *ActorService) GetActorsByNameService(name string, page int, size int) (model.ActorPage, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return model.ActorPage{}, fmt.Errorf(
			"%w: actor name cannot be blank",
			ErrInvalidInput,
		)
	}

	if page < 0 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: page cannot be negative",
			ErrInvalidInput,
		)
	}

	if size < 1 || size > 100 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: size must be between 1 and 100",
			ErrInvalidInput,
		)
	}

	offset := page * size

	actors, err := s.Repo.GetActorsByName(name, size, offset)

	if err != nil {
		return model.ActorPage{}, err
	}

	total, err := s.Repo.CountActorsByName(name)
	if err != nil {
		return model.ActorPage{}, err
	}

	return model.ActorPage{
		Data:  actors,
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

func (s *ActorService) CreateActorService(input model.CreateActorInput) (model.Actor, error) {
	name := strings.TrimSpace(input.Name)

	if name == "" {
		return model.Actor{}, fmt.Errorf(
			"%w: actor name cannot be blank",
			ErrInvalidInput,
		)
	}

	birthDate := strings.TrimSpace(input.BirthDate)

	if err := validateBirthDate(birthDate); err != nil {
		return model.Actor{}, err
	}

	actor := model.Actor{
		Name:      name,
		BirthDate: birthDate,
	}

	return s.Repo.CreateActor(actor)
}

func (s *ActorService) UpdateActorService(id int, input model.UpdateActorInput) (model.Actor, error) {
	if input.ID != nil {
		return model.Actor{}, fmt.Errorf(
			"%w: actor id cannot be changed",
			ErrInvalidInput,
		)
	}

	if input.Name == nil && input.BirthDate == nil && input.MovieIDs == nil {
		return model.Actor{}, fmt.Errorf(
			"%w: update contains no fields",
			ErrInvalidInput,
		)
	}

	actor, err := s.Repo.GetActorByID(id)
	if err != nil {
		return model.Actor{}, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return model.Actor{}, fmt.Errorf(
				"%w: actor name cannot be blank",
				ErrInvalidInput,
			)
		}
		actor.Name = name
	}

	if input.BirthDate != nil {
		birthDate := strings.TrimSpace(*input.BirthDate)

		if err := validateBirthDate(birthDate); err != nil {
			return model.Actor{}, err
		}

		actor.BirthDate = birthDate
	}

	if input.MovieIDs != nil {
		if err := validateIDs(*input.MovieIDs); err != nil {
			return model.Actor{}, err
		}
	}

	return s.Repo.UpdateActorWithMovies(
		actor,
		input.MovieIDs,
	)
}

func (s *ActorService) DeleteActorService(
	id int,
	force bool,
) error {
	actor, err := s.Repo.GetActorByID(id)
	if err != nil {
		return err
	}

	if force {
		return s.Repo.ForceDeleteActor(id)
	}

	movieCount, err := s.Repo.CountActorMovies(id)
	if err != nil {
		return err
	}

	if movieCount > 0 {
		return ActorHasMoviesError{
			Resource:        "actor",
			ResourceName:    actor.Name,
			RelatedResource: "movie",
			Count:           movieCount,
		}
	}

	return s.Repo.DeleteActor(id)
}
