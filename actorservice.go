package main

import (
	"errors"
	"strings"
)

type ActorService struct {
	repo *ActorRepo
}

func (s *ActorService) GetAllActorsService() ([]Actor, error) {
	actors, err := s.repo.GetAllActors()

	if err != nil {
		return nil, err
	}

	return actors, nil
}

func (s *ActorService) GetActorByIdService(id int) (Actor, error) {
	return s.repo.GetActorById(id)
}

func (s *ActorService) GetActorsByNameService(name string) ([]Actor, error) {
	return s.repo.GetActorsByName(name)
}

func (s *ActorService) CreateActorService(input CreateActorRequest) (Actor, error) {
	actor := Actor{
		Name:      input.Name,
		BirthDate: input.BirthDate,
	}

	return s.repo.CreateActor(actor)
}

func (s *ActorService) UpdateActorService(id int, input UpdateActorRequest) (Actor, error) {
	if input.ID != nil {
		return Actor{}, errors.New("Id cannot be changed")
	}

	if input.Name == nil && input.BirthDate == nil && input.MovieIDs == nil {
		return Actor{}, errors.New("empty update")
	}

	actor, err := s.repo.GetActorById(id)
	if err != nil {
		return Actor{}, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return Actor{}, errors.New("name is empty")
		}
		actor.Name = name
	}

	if input.BirthDate != nil {
		actor.BirthDate = *input.BirthDate
	}

	if input.Name != nil || input.BirthDate != nil {
		actor, err = s.repo.UpdateActor(actor)
		if err != nil {
			return Actor{}, err
		}
	}

	if input.MovieIDs != nil {
		if err := s.repo.ReplaceActorMovies(id, *input.MovieIDs); err != nil {
			return Actor{}, err
		}
	}

	return actor, nil
}

func (s *ActorService) DeleteActorService(id int) error {
	return s.repo.DeleteActor(id)
}
