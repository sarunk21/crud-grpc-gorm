package worker

import "log"

// Server is a manager/orchestrator for all consumer workers
type Server struct {
	userWorker  *UserWorker
	emailWorker *EmailWorker
}

func NewServer(userWorker *UserWorker, emailWorker *EmailWorker) *Server {
	return &Server{
		userWorker:  userWorker,
		emailWorker: emailWorker,
	}
}

func (s *Server) Start() error {
	log.Println("Initializing all workers...")

	if err := s.userWorker.StartConsuming(); err != nil {
		return err
	}
	if err := s.emailWorker.StartConsuming(); err != nil {
		return err
	}

	log.Println("All workers started successfully. Press CTRL+C to exit.")
	// Keep the whole worker application running here
	select {}
}
