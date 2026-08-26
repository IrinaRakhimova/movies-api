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

type ActorPage struct {
	Data  []model.Actor `json:"data"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
	Total int           `json:"total"`
}

type ActorService struct {
	Repo *repository.ActorRepo
}

func (s *ActorService) GetAllActorsService(page int, size int) (ActorPage, error) {
	if page < 0 {
		return ActorPage{}, fmt.Errorf(
			"%w: page cannot be negative",
			ErrInvalidInput,
		)
	}

	if size < 1 || size > 100 {
		return ActorPage{}, fmt.Errorf(
			"%w: size must be between 1 and 100",
			ErrInvalidInput,
		)
	}

	offset := page * size


	actors, err := s.Repo.GetAllActors(size, offset)
	if err != nil {
		return ActorPage{}, err
	}

	total, err := s.Repo.CountActors()
	if err != nil {
		return ActorPage{}, err
	}

	return ActorPage{
		Data:  actors,
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

func (s *ActorService) GetActorByIDService(id int) (model.Actor, error) {
	return s.Repo.GetActorByID(id)
}

func (s *ActorService) GetActorsByNameService(name string, page int, size int) (ActorPage, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return ActorPage{}, fmt.Errorf(
			"%w: actor name cannot be blank",
			ErrInvalidInput,
		)
	}

		if page < 0 {
		return ActorPage{}, fmt.Errorf(
			"%w: page cannot be negative",
			ErrInvalidInput,
		)
	}

	if size < 1 || size > 100 {
		return ActorPage{}, fmt.Errorf(
			"%w: size must be between 1 and 100",
			ErrInvalidInput,
		)
	}

	offset := page * size

	actors, err := s.Repo.GetActorsByName(name, size, offset)

	if err != nil {
		return ActorPage{}, err
	}

	total, err := s.Repo.CountActorsByName(name)
	if err != nil {
		return ActorPage{}, err
	}

	return ActorPage{
		Data:  actors,
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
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
			ActorName: actor.Name,
			Count:     movieCount,
		}
	}

	return s.Repo.DeleteActor(id)
}
