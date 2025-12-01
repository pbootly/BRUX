package service

import (
	"context"
	"fmt"
	"log"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
	"github.com/pbootly/brux/internal/repository"
)

type PackageService interface {
	Install(ctx context.Context, packageName string) error
	Build(ctx context.Context, packageName string) error
	Search(ctx context.Context, term string) error
	GetPackage(ctx context.Context, packageName string) (*domain.Package, error)
	ListPackages(ctx context.Context) ([]*domain.Package, error)
}

type packageService struct {
	repo   repository.PackageRepository
	config *config.Config
}

// NewPackageService creates a new package service
func NewPackageService(repo repository.PackageRepository, cfg *config.Config) PackageService {
	return &packageService{
		repo:   repo,
		config: cfg,
	}
}

func (s *packageService) Install(ctx context.Context, packageName string) error {
	if s.config.Verbose {
		log.Printf("Installing package: %s", packageName)
	}

	// Get package information
	pkg, err := s.repo.GetByName(ctx, packageName)
	if err != nil {
		return fmt.Errorf("package not found: %w", err)
	}

	log.Printf("Installing %s version %s", pkg.Name, pkg.Version)

	return fmt.Errorf("install functionality not yet implemented")
}

func (s *packageService) Build(ctx context.Context, packageName string) error {
	if s.config.Verbose {
		log.Printf("Building package: %s", packageName)
	}

	// Get package information
	pkg, err := s.repo.GetByName(ctx, packageName)
	if err != nil {
		return fmt.Errorf("package not found: %w", err)
	}

	// TODO: Implement build functionality
	log.Printf("Building %s version %s", pkg.Name, pkg.Version)

	return fmt.Errorf("build functionality not yet implemented")
}

func (s *packageService) Search(ctx context.Context, term string) error {
	if s.config.Verbose {
		log.Printf("Searching for packages matching: %s", term)
	}

	packages, err := s.repo.Search(ctx, term)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if len(packages) == 0 {
		fmt.Printf("No packages found matching '%s'\n", term)
		return nil
	}

	fmt.Printf("Found %d package(s) matching '%s':\n", len(packages), term)
	for _, pkg := range packages {
		fmt.Printf("  %s/%s - %s\n", pkg.Category, pkg.Name, pkg.Description)
	}

	return nil
}

func (s *packageService) GetPackage(ctx context.Context, packageName string) (*domain.Package, error) {
	return s.repo.GetByName(ctx, packageName)
}

func (s *packageService) ListPackages(ctx context.Context) ([]*domain.Package, error) {
	return s.repo.GetAll(ctx)
}
