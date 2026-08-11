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
		actor, err := s.repo.CreateActor(input)

		if err != nil {
			return Actor{}, err
		}

		return actor, nil
}