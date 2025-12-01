package service

import (
	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/repository"
)

// Services container holds all application services
type Services struct {
	Package    PackageService
	Dependency DependencyService
	Build      BuildService
	Repository RepositoryService
}

// NewServices creates and initializes all services
func NewServices(cfg *config.Config) (*Services, error) {
	// Initialize repositories
	packageRepo := repository.NewPackageRepository(cfg)
	buildRepo := repository.NewBuildRepository(cfg)
	repoRepo := repository.NewRepositoryManager(cfg)

	// Initialize services
	packageService := NewPackageService(packageRepo, cfg)
	dependencyService := NewDependencyService(packageRepo, cfg)
	buildService := NewBuildService(buildRepo, cfg)
	repositoryService := NewRepositoryService(repoRepo, cfg)

	return &Services{
		Package:    packageService,
		Dependency: dependencyService,
		Build:      buildService,
		Repository: repositoryService,
	}, nil
}
