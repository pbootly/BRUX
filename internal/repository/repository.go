package repository

import (
	"context"
	"fmt"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
)

type RepositoryManager interface {
	Sync(ctx context.Context, repoName string) error
	SyncAll(ctx context.Context) error
	List(ctx context.Context) ([]*domain.Repository, error)
	Add(ctx context.Context, repo *domain.Repository) error
	Remove(ctx context.Context, repoName string) error
	Update(ctx context.Context, repo *domain.Repository) error
	GetByName(ctx context.Context, name string) (*domain.Repository, error)
}

type repositoryManager struct {
	config *config.Config
	// TODO: replace with SQLite
	repositories map[string]*domain.Repository
}

func NewRepositoryManager(cfg *config.Config) RepositoryManager {
	manager := &repositoryManager{
		config:       cfg,
		repositories: make(map[string]*domain.Repository),
	}

	// Initialize with configured repositories
	for _, configRepo := range cfg.Repositories {
		repo := &domain.Repository{
			Name:        configRepo.Name,
			URL:         configRepo.URL,
			Branch:      configRepo.Branch,
			LocalPath:   configRepo.LocalPath,
			Description: configRepo.Description,
			Enabled:     configRepo.Enabled,
		}
		manager.repositories[repo.Name] = repo
	}

	return manager
}

func (rm *repositoryManager) Sync(ctx context.Context, repoName string) error {
	repo, exists := rm.repositories[repoName]
	if !exists {
		return fmt.Errorf("repository '%s' not found", repoName)
	}

	if !repo.Enabled {
		return fmt.Errorf("repository '%s' is disabled", repoName)
	}

	// TODO: Implement actual repository sync logic (git clone/pull, etc.)
	return fmt.Errorf("repository sync not yet implemented")
}

func (rm *repositoryManager) SyncAll(ctx context.Context) error {
	for name, repo := range rm.repositories {
		if !repo.Enabled {
			continue
		}

		if err := rm.Sync(ctx, name); err != nil {
			return fmt.Errorf("failed to sync repository '%s': %w", name, err)
		}
	}
	return nil
}

func (rm *repositoryManager) List(ctx context.Context) ([]*domain.Repository, error) {
	repos := make([]*domain.Repository, 0, len(rm.repositories))
	for _, repo := range rm.repositories {
		repos = append(repos, repo)
	}
	return repos, nil
}

func (rm *repositoryManager) Add(ctx context.Context, repo *domain.Repository) error {
	if _, exists := rm.repositories[repo.Name]; exists {
		return fmt.Errorf("repository '%s' already exists", repo.Name)
	}

	rm.repositories[repo.Name] = repo
	return nil
}

func (rm *repositoryManager) Remove(ctx context.Context, repoName string) error {
	if _, exists := rm.repositories[repoName]; !exists {
		return fmt.Errorf("repository '%s' not found", repoName)
	}

	delete(rm.repositories, repoName)
	return nil
}

func (rm *repositoryManager) Update(ctx context.Context, repo *domain.Repository) error {
	if _, exists := rm.repositories[repo.Name]; !exists {
		return fmt.Errorf("repository '%s' not found", repo.Name)
	}

	rm.repositories[repo.Name] = repo
	return nil
}

func (rm *repositoryManager) GetByName(ctx context.Context, name string) (*domain.Repository, error) {
	repo, exists := rm.repositories[name]
	if !exists {
		return nil, fmt.Errorf("repository '%s' not found", name)
	}
	return repo, nil
}
