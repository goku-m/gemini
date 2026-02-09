package service

import (
	"github.com/goku-m/gemini/internal/lib/job"
	"github.com/goku-m/gemini/internal/repository"
	"github.com/goku-m/gemini/internal/server"
)

type Services struct {
	Auth    *AuthService
	Job     *job.JobService
	Product *ProductService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	// s.Job.SetAuthService(authService)

	// awsClient, err := aws.NewAWS(s)
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to create AWS client: %w", err)
	// }

	return &Services{
		Job:     s.Job,
		Auth:    authService,
		Product: NewProductService(s, repos.Product),
	}, nil
}
