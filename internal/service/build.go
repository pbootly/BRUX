package service

import (
	"context"
	"fmt"
	"log"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/domain"
	"github.com/pbootly/brux/internal/repository"
)

type BuildService interface {
	Build(ctx context.Context, pkg *domain.Package) (*domain.BuildInfo, error)
	GetBuildStatus(ctx context.Context, packageName string) (*domain.BuildInfo, error)
	CleanBuildDir(ctx context.Context, packageName string) error
}

type buildService struct {
	repo   repository.BuildRepository
	config *config.Config
}

func NewBuildService(repo repository.BuildRepository, cfg *config.Config) BuildService {
	return &buildService{
		repo:   repo,
		config: cfg,
	}
}

func (s *buildService) Build(ctx context.Context, pkg *domain.Package) (*domain.BuildInfo, error) {
	if s.config.Verbose {
		log.Printf("Building package: %s", pkg.Name)
	}

	buildInfo := &domain.BuildInfo{
		Package: pkg,
		Status:  "pending",
	}

	if err := s.repo.Save(ctx, buildInfo); err != nil {
		return nil, fmt.Errorf("failed to save build info: %w", err)
	}

	return buildInfo, fmt.Errorf("build functionality not yet implemented")
}

func (s *buildService) GetBuildStatus(ctx context.Context, packageName string) (*domain.BuildInfo, error) {
	return s.repo.GetByPackageName(ctx, packageName)
}

func (s *buildService) CleanBuildDir(ctx context.Context, packageName string) error {
	if s.config.Verbose {
		log.Printf("Cleaning build directory for: %s", packageName)
	}

	return fmt.Errorf("clean build directory functionality not yet implemented")
}
