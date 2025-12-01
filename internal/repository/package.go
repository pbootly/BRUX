package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
)

type PackageRepository interface {
	GetByName(ctx context.Context, name string) (*domain.Package, error)
	GetAll(ctx context.Context) ([]*domain.Package, error)
	Search(ctx context.Context, term string) ([]*domain.Package, error)
	Save(ctx context.Context, pkg *domain.Package) error
	Delete(ctx context.Context, name string) error
	GetByCategory(ctx context.Context, category string) ([]*domain.Package, error)
}

type packageRepository struct {
	config *config.Config
	// TODO: replace with SQLite
	packages map[string]*domain.Package
}

func NewPackageRepository(cfg *config.Config) PackageRepository {
	return &packageRepository{
		config:   cfg,
		packages: make(map[string]*domain.Package),
	}
}

func (r *packageRepository) GetByName(ctx context.Context, name string) (*domain.Package, error) {
	pkg, exists := r.packages[name]
	if !exists {
		return nil, fmt.Errorf("package '%s' not found", name)
	}
	return pkg, nil
}

func (r *packageRepository) GetAll(ctx context.Context) ([]*domain.Package, error) {
	packages := make([]*domain.Package, 0, len(r.packages))
	for _, pkg := range r.packages {
		packages = append(packages, pkg)
	}
	return packages, nil
}

func (r *packageRepository) Search(ctx context.Context, term string) ([]*domain.Package, error) {
	var matches []*domain.Package
	term = strings.ToLower(term)

	for _, pkg := range r.packages {
		if strings.Contains(strings.ToLower(pkg.Name), term) ||
			strings.Contains(strings.ToLower(pkg.Description), term) {
			matches = append(matches, pkg)
			continue
		}

		// Search in tags
		for _, tag := range pkg.Tags {
			if strings.Contains(strings.ToLower(tag), term) {
				matches = append(matches, pkg)
				break
			}
		}
	}

	return matches, nil
}

func (r *packageRepository) Save(ctx context.Context, pkg *domain.Package) error {
	if pkg.Name == "" {
		return fmt.Errorf("package name cannot be empty")
	}

	r.packages[pkg.Name] = pkg
	return nil
}

func (r *packageRepository) Delete(ctx context.Context, name string) error {
	if _, exists := r.packages[name]; !exists {
		return fmt.Errorf("package '%s' not found", name)
	}

	delete(r.packages, name)
	return nil
}

func (r *packageRepository) GetByCategory(ctx context.Context, category string) ([]*domain.Package, error) {
	var packages []*domain.Package
	for _, pkg := range r.packages {
		if pkg.Category == category {
			packages = append(packages, pkg)
		}
	}
	return packages, nil
}
