package service

import (
	"context"
	"fmt"
	"strings"

	"movies/apperror"
	"movies/model"
	"movies/repository"
)

type ActorService struct {
	Repo *repository.ActorRepo
}

func (s *ActorService) GetAllActorsService(ctx context.Context, page int, size int) (model.ActorPage, error) {
	if page < 0 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: page cannot be negative",
			apperror.ErrInvalidInput,
		)
	}

	if size < 1 || size > 100 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: size must be between 1 and 100",
			apperror.ErrInvalidInput,
		)
	}

	offset := page * size

	actors, err := s.Repo.GetAllActors(ctx, size, offset)
	if err != nil {
		return model.ActorPage{}, err
	}

	total, err := s.Repo.CountActors(ctx)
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

func (s *ActorService) GetActorByIDService(ctx context.Context, id int) (model.Actor, error) {
	return s.Repo.GetActorByID(ctx, id)
}

func (s *ActorService) GetActorsByNameService(ctx context.Context, name string, page int, size int) (model.ActorPage, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return model.ActorPage{}, fmt.Errorf(
			"%w: actor name cannot be blank",
			apperror.ErrInvalidInput,
		)
	}

	if page < 0 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: page cannot be negative",
			apperror.ErrInvalidInput,
		)
	}

	if size < 1 || size > 100 {
		return model.ActorPage{}, fmt.Errorf(
			"%w: size must be between 1 and 100",
			apperror.ErrInvalidInput,
		)
	}

	offset := page * size

	actors, err := s.Repo.GetActorsByName(ctx, name, size, offset)
	if err != nil {
		return model.ActorPage{}, err
	}

	total, err := s.Repo.CountActorsByName(ctx, name)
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

func (s *ActorService) CreateActorService(ctx context.Context, input model.CreateActorInput) (model.Actor, error) {
	name := strings.TrimSpace(input.Name)

	if name == "" {
		return model.Actor{}, fmt.Errorf(
			"%w: actor name cannot be blank",
			apperror.ErrInvalidInput,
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

	return s.Repo.CreateActor(ctx, actor)
}

func (s *ActorService) UpdateActorService(ctx context.Context, id int, input model.UpdateActorInput) (model.Actor, error) {
	if input.ID != nil {
		return model.Actor{}, fmt.Errorf(
			"%w: actor id cannot be changed",
			apperror.ErrInvalidInput,
		)
	}

	if input.Name == nil && input.BirthDate == nil && input.MovieIDs == nil {
		return model.Actor{}, fmt.Errorf(
			"%w: update contains no fields",
			apperror.ErrInvalidInput,
		)
	}

	actor, err := s.Repo.GetActorByID(ctx, id)
	if err != nil {
		return model.Actor{}, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return model.Actor{}, fmt.Errorf(
				"%w: actor name cannot be blank",
				apperror.ErrInvalidInput,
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

	return s.Repo.UpdateActorWithMovies(ctx, actor, input.MovieIDs)
}

func (s *ActorService) DeleteActorService(ctx context.Context, id int, force bool) error {
	actor, err := s.Repo.GetActorByID(ctx, id)
	if err != nil {
		return err
	}

	if force {
		return s.Repo.ForceDeleteActor(ctx, id)
	}

	movieCount, err := s.Repo.CountActorMovies(ctx, id)
	if err != nil {
		return err
	}

	if movieCount > 0 {
		return apperror.AssociationError{
			Resource:        "actor",
			ResourceName:    actor.Name,
			RelatedResource: "movie",
			Count:           movieCount,
		}
	}

	return s.Repo.DeleteActor(ctx, id)
}
