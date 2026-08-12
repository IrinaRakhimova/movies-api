package main

type ActorService struct {
	repo *ActorRepo
}

func (s *ActorService) GetAll() ([]Actor, error) {
	actors, err := s.repo.GetAllActors()

	if err != nil {
		return nil, err
	}

	return actors, nil
}

func (s *ActorService) Create(input CreateActorRequest) (Actor, error) {
	actor := Actor{
		Name: input.Name,
		BirthDate: input.BirthDate,
	}

	return s.repo.CreateActor(actor)
}
