package service

import (
	"context"
	"fmt"
	"log"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
	"github.com/pbootly/brux/internal/repository"
)

type RepositoryService interface {
	Sync(ctx context.Context, repoName string) error
	SyncAll(ctx context.Context) error
	List(ctx context.Context) ([]*domain.Repository, error)
	Add(ctx context.Context, repo *domain.Repository) error
	Remove(ctx context.Context, repoName string) error
	Update(ctx context.Context, repo *domain.Repository) error
}

type repositoryService struct {
	repo   repository.RepositoryManager
	config *config.Config
}

// NewRepositoryService creates a new repository service
func NewRepositoryService(repo repository.RepositoryManager, cfg *config.Config) RepositoryService {
	return &repositoryService{
		repo:   repo,
		config: cfg,
	}
}

func (s *repositoryService) Sync(ctx context.Context, repoName string) error {
	if s.config.Verbose {
		log.Printf("Syncing repository: %s", repoName)
	}

	return s.repo.Sync(ctx, repoName)
}

func (s *repositoryService) SyncAll(ctx context.Context) error {
	if s.config.Verbose {
		log.Println("Syncing all repositories")
	}

	return s.repo.SyncAll(ctx)
}

func (s *repositoryService) List(ctx context.Context) ([]*domain.Repository, error) {
	return s.repo.List(ctx)
}

func (s *repositoryService) Add(ctx context.Context, repo *domain.Repository) error {
	if s.config.Verbose {
		log.Printf("Adding repository: %s", repo.Name)
	}

	if repo.Name == "" {
		return fmt.Errorf("repository name cannot be empty")
	}

	if repo.URL == "" {
		return fmt.Errorf("repository URL cannot be empty")
	}

	return s.repo.Add(ctx, repo)
}

func (s *repositoryService) Remove(ctx context.Context, repoName string) error {
	if s.config.Verbose {
		log.Printf("Removing repository: %s", repoName)
	}

	return s.repo.Remove(ctx, repoName)
}

func (s *repositoryService) Update(ctx context.Context, repo *domain.Repository) error {
	if s.config.Verbose {
		log.Printf("Updating repository: %s", repo.Name)
	}

	return s.repo.Update(ctx, repo)
}
