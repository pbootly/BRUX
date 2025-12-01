package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/pbootly/brux/internal/config"
	"github.com/pbootly/brux/internal/service"
)

func main() {
	var (
		configPath = flag.String("config", "", "Path to configuration file")
		verbose    = flag.Bool("verbose", false, "Enable verbose logging")
		help       = flag.Bool("help", false, "Show help message")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if *verbose {
		cfg.Verbose = true
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\nReceived interrupt signal, shutting down...")
		cancel()
	}()

	services, err := service.NewServices(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize services: %v", err)
	}

	args := flag.Args()
	if len(args) == 0 {
		showHelp()
		return
	}

	command := args[0]
	packageArgs := args[1:]

	if err := executeCommand(ctx, services, command, packageArgs); err != nil {
		log.Fatalf("Command failed: %v", err)
	}
}

func executeCommand(ctx context.Context, services *service.Services, command string, args []string) error {
	switch command {
	case "install":
		if len(args) == 0 {
			return fmt.Errorf("install command requires package name")
		}
		return services.Package.Install(ctx, args[0])
	case "build":
		if len(args) == 0 {
			return fmt.Errorf("build command requires package name")
		}
		return services.Package.Build(ctx, args[0])
	case "resolve":
		if len(args) == 0 {
			return fmt.Errorf("resolve command requires package name")
		}
		deps, err := services.Dependency.Resolve(ctx, args[0])
		if err != nil {
			return err
		}
		fmt.Println("Dependencies:")
		for _, dep := range deps {
			fmt.Printf("  - %v\n", dep)
		}
		return nil
	case "search":
		if len(args) == 0 {
			return fmt.Errorf("search command requires search term")
		}
		return services.Package.Search(ctx, args[0])
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func showHelp() {
	fmt.Println("BRUX - Builds, Resolves, Unpacks, and eXecutes slackbuild package dependencies")
	fmt.Println()
	fmt.Println("Usage: brux [options] <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  install <package>  Install a package and its dependencies")
	fmt.Println("  build <package>    Build a package from SlackBuild")
	fmt.Println("  resolve <package>  Resolve and display package dependencies")
	fmt.Println("  search <term>      Search for packages")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -config string     Path to configuration file")
	fmt.Println("  -verbose          Enable verbose logging")
	fmt.Println("  -help             Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  brux install vim")
	fmt.Println("  brux build -verbose firefox")
	fmt.Println("  brux resolve gcc")
}
