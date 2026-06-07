package service

import (
	"github.com/GangaRamPrasad2004/tasker/internal/lib/job"
	"github.com/GangaRamPrasad2004/tasker/internal/repository"
	"github.com/GangaRamPrasad2004/tasker/internal/server"
)

type Services struct {
	Auth *AuthService
	Job  *job.JobService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	return &Services{
		Job:  s.Job,
		Auth: authService,
	}, nil
}
