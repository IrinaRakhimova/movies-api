package service

import (
	"errors"
	"strings"
	"movies/repository"
)

type ActorService struct {
	Repo *repository.ActorRepo
}

func (s *ActorService) GetAllActorsService() ([]repository.Actor, error) {
	actors, err := s.Repo.GetAllActors()

	if err != nil {
		return nil, err
	}

	return actors, nil
}

func (s *ActorService) GetActorByIdService(id int) (repository.Actor, error) {
	return s.Repo.GetActorById(id)
}

func (s *ActorService) GetActorsByNameService(name string) ([]repository.Actor, error) {
	return s.Repo.GetActorsByName(name)
}

func (s *ActorService) CreateActorService(input repository.CreateActorRequest) (repository.Actor, error) {
	actor := repository.Actor{
		Name:      input.Name,
		BirthDate: input.BirthDate,
	}

	return s.Repo.CreateActor(actor)
}

func (s *ActorService) UpdateActorService(id int, input repository.UpdateActorRequest) (repository.Actor, error) {
	if input.ID != nil {
		return repository.Actor{}, errors.New("Id cannot be changed")
	}

	if input.Name == nil && input.BirthDate == nil && input.MovieIDs == nil {
		return repository.Actor{}, errors.New("empty update")
	}

	actor, err := s.Repo.GetActorById(id)
	if err != nil {
		return repository.Actor{}, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return repository.Actor{}, errors.New("name is empty")
		}
		actor.Name = name
	}

	if input.BirthDate != nil {
		actor.BirthDate = *input.BirthDate
	}

	if input.Name != nil || input.BirthDate != nil {
		actor, err = s.Repo.UpdateActor(actor)
		if err != nil {
			return repository.Actor{}, err
		}
	}

	if input.MovieIDs != nil {
		if err := s.Repo.ReplaceActorMovies(id, *input.MovieIDs); err != nil {
			return repository.Actor{}, err
		}
	}

	return actor, nil
}
