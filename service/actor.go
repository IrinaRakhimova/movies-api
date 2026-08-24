package service

import (
	"fmt"
	"movies/model"
	"movies/repository"
	"strings"
)

type CreateActorInput struct {
	Name      string
	BirthDate string
}

type UpdateActorInput struct {
	ID        *int
	Name      *string
	BirthDate *string
	MovieIDs  *[]int
}

type ActorService struct {
	Repo *repository.ActorRepo
}

func (s *ActorService) GetAllActorsService() ([]model.Actor, error) {
	return s.Repo.GetAllActors()
}

func (s *ActorService) GetActorByIdService(id int) (model.Actor, error) {
	return s.Repo.GetActorById(id)
}

func (s *ActorService) GetActorsByNameService(name string) ([]model.Actor, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return nil, fmt.Errorf(
			"%w: actor name cannot be blank",
			ErrInvalidInput,
		)
	}

	return s.Repo.GetActorsByName(name)
}

func (s *ActorService) CreateActorService(input CreateActorInput) (model.Actor, error) {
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

func (s *ActorService) UpdateActorService(id int, input UpdateActorInput) (model.Actor, error) {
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

	actor, err := s.Repo.GetActorById(id)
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
	actor, err := s.Repo.GetActorById(id)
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
			ActorName: actor.Name,
			Count:     movieCount,
		}
	}

	return s.Repo.DeleteActor(id)
}
