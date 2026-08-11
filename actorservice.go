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