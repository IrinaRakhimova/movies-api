package main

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