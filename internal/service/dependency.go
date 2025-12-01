package service

import (
	"context"
	"fmt"
	"log"
	"slices"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
	"github.com/pbootly/brux/internal/repository"
)

type DependencyService interface {
	Resolve(ctx context.Context, packageName string) ([]*domain.Dependency, error)
	ResolveFull(ctx context.Context, packageName string) ([]*domain.Package, error)
	CheckDependencies(ctx context.Context, packageName string) error
}

type dependencyService struct {
	repo   repository.PackageRepository
	config *config.Config
}

func NewDependencyService(repo repository.PackageRepository, cfg *config.Config) DependencyService {
	return &dependencyService{
		repo:   repo,
		config: cfg,
	}
}

func (s *dependencyService) Resolve(ctx context.Context, packageName string) ([]*domain.Dependency, error) {
	if s.config.Verbose {
		log.Printf("Resolving dependencies for: %s", packageName)
	}

	pkg, err := s.repo.GetByName(ctx, packageName)
	if err != nil {
		return nil, fmt.Errorf("package not found: %w", err)
	}

	var dependencies []*domain.Dependency
	visited := make(map[string]bool)

	if err := s.resolveDependencies(ctx, pkg, &dependencies, visited, 0); err != nil {
		return nil, err
	}

	return dependencies, nil
}

func (s *dependencyService) ResolveFull(ctx context.Context, packageName string) ([]*domain.Package, error) {
	deps, err := s.Resolve(ctx, packageName)
	if err != nil {
		return nil, err
	}

	var packages []*domain.Package
	for _, dep := range deps {
		pkg, err := s.repo.GetByName(ctx, dep.Name)
		if err != nil {
			if dep.Optional && s.config.Dependency.SkipOptional {
				if s.config.Verbose {
					log.Printf("Skipping optional dependency: %s", dep.Name)
				}
				continue
			}
			return nil, fmt.Errorf("dependency package not found: %s", dep.Name)
		}
		packages = append(packages, pkg)
	}

	return packages, nil
}

func (s *dependencyService) CheckDependencies(ctx context.Context, packageName string) error {
	if s.config.Verbose {
		log.Printf("Checking dependencies for: %s", packageName)
	}

	_, err := s.Resolve(ctx, packageName)
	return err
}

func (s *dependencyService) resolveDependencies(ctx context.Context, pkg *domain.Package, dependencies *[]*domain.Dependency, visited map[string]bool, depth int) error {
	if depth >= s.config.Dependency.MaxDepth {
		return fmt.Errorf("dependency resolution exceeded maximum depth of %d", s.config.Dependency.MaxDepth)
	}

	if visited[pkg.Name] {
		return nil // Avoid circular dependencies
	}
	visited[pkg.Name] = true

	for _, reqName := range pkg.Requires {
		if reqName == "" {
			continue
		}

		if s.shouldIgnoreDependency(reqName) {
			continue
		}

		dependency := &domain.Dependency{
			Name: reqName,
			Type: "runtime",
		}

		*dependencies = append(*dependencies, dependency)

		depPkg, err := s.repo.GetByName(ctx, reqName)
		if err != nil {
			if s.config.Verbose {
				log.Printf("Warning: dependency package not found: %s", reqName)
			}
			continue
		}

		if err := s.resolveDependencies(ctx, depPkg, dependencies, visited, depth+1); err != nil {
			return err
		}
	}

	return nil
}

func (s *dependencyService) shouldIgnoreDependency(packageName string) bool {
	return slices.Contains(s.config.Dependency.IgnorePackages, packageName)
}
