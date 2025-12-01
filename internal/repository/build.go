package repository

import (
	"context"
	"fmt"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
)

type BuildRepository interface {
	Save(ctx context.Context, build *domain.BuildInfo) error
	GetByPackageName(ctx context.Context, packageName string) (*domain.BuildInfo, error)
	GetAll(ctx context.Context) ([]*domain.BuildInfo, error)
	Delete(ctx context.Context, packageName string) error
	UpdateStatus(ctx context.Context, packageName, status string) error
}

type buildRepository struct {
	config *config.Config
	// TODO: replace with sqlite
	builds map[string]*domain.BuildInfo
}

func NewBuildRepository(cfg *config.Config) BuildRepository {
	return &buildRepository{
		config: cfg,
		builds: make(map[string]*domain.BuildInfo),
	}
}

func (r *buildRepository) Save(ctx context.Context, build *domain.BuildInfo) error {
	if build.Package == nil || build.Package.Name == "" {
		return fmt.Errorf("build must have a valid package with name")
	}

	r.builds[build.Package.Name] = build
	return nil
}

func (r *buildRepository) GetByPackageName(ctx context.Context, packageName string) (*domain.BuildInfo, error) {
	build, exists := r.builds[packageName]
	if !exists {
		return nil, fmt.Errorf("build info for package '%s' not found", packageName)
	}
	return build, nil
}

func (r *buildRepository) GetAll(ctx context.Context) ([]*domain.BuildInfo, error) {
	builds := make([]*domain.BuildInfo, 0, len(r.builds))
	for _, build := range r.builds {
		builds = append(builds, build)
	}
	return builds, nil
}

func (r *buildRepository) Delete(ctx context.Context, packageName string) error {
	if _, exists := r.builds[packageName]; !exists {
		return fmt.Errorf("build info for package '%s' not found", packageName)
	}

	delete(r.builds, packageName)
	return nil
}

func (r *buildRepository) UpdateStatus(ctx context.Context, packageName, status string) error {
	build, exists := r.builds[packageName]
	if !exists {
		return fmt.Errorf("build info for package '%s' not found", packageName)
	}

	build.Status = status
	return nil
}
