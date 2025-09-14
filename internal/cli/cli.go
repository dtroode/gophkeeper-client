package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/dtroode/gophkeeper-client/config"
	"github.com/dtroode/gophkeeper-client/internal/cli/handlers"
	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/dtroode/gophkeeper-client/internal/model"
)

// CLI represents the interactive and single-command CLI application.
type CLI struct {
	config        *config.Config
	authHandler   *handlers.AuthHandler
	recordHandler *handlers.RecordHandler
}

// New creates a new CLI with provided services and logger.
func New(
	config *config.Config,
	authService model.AuthService,
	recordService model.RecordsService,
	logger *logger.Logger,
) *CLI {
	return &CLI{
		config:        config,
		authHandler:   handlers.NewAuth(authService, logger),
		recordHandler: handlers.NewRecord(recordService, logger),
	}
}

// Run executes a single command or starts REPL if no args provided.
func (c *CLI) Run(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return c.executeCommand(ctx, args)
	}

	return c.startREPL(ctx)
}

func (c *CLI) executeCommand(ctx context.Context, args []string) error {
	command := args[0]
	commandArgs := args[1:]

	switch command {
	case "register":
		return c.authHandler.Register(ctx)
	case "login":
		return c.authHandler.Login(ctx)
	case "save":
		return c.handleSave(ctx, commandArgs)
	case "update":
		return c.handleUpdate(ctx, commandArgs)
	case "get":
		return c.handleGet(ctx, commandArgs)
	case "list":
		return c.handleList(ctx, commandArgs)
	case "delete":
		return c.handleDelete(ctx, commandArgs)
	case "help":
		PrintUsage()
		return nil
	case "exit", "quit":
		fmt.Println("Goodbye!")
		return nil
	default:
		fmt.Printf("Unknown command: %s\n", command)
		PrintUsage()
		return fmt.Errorf("unknown command: %s", command)
	}
}

func (c *CLI) startREPL(ctx context.Context) error {
	fmt.Println("GophKeeper CLI - Interactive Mode")
	fmt.Println("Type 'help' for available commands or 'exit' to quit")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Goodbye!")
			return nil
		default:
		}

		fmt.Print("gophkeeper> ")

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		args := strings.Fields(line)
		if len(args) == 0 {
			continue
		}

		if args[0] == "exit" || args[0] == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		if err := c.executeCommand(ctx, args); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("input error: %w", err)
	}

	return nil
}

// PrintUsage prints usage information to stdout.
func PrintUsage() {
	fmt.Println(`GophKeeper CLI - Secure password manager

Usage:
  gophkeeper [command] [options]    # Run single command
  gophkeeper                        # Start interactive mode

Commands:
  register          Register new user
  login             Login user
  save <type>       Save data (login|binary|note|card)
  update <type> <id> Update data by ID
  get <type> <id>   Get data by ID
  list <type>       List all records of type
  delete <id>       Delete record by ID
  help              Show this help message
  exit, quit        Exit interactive mode

Environment Variables:
  GOPHKEEPER_VERSION=1     Show version and build date
  SERVER_ADDR              Server address (default: localhost:50051)
  SERVER_USE_SSL           Use SSL for server connection (default: false)
  LOG_LEVEL                Log level (default: 0)

Examples:
  # Interactive mode
  gophkeeper
  gophkeeper> register
  gophkeeper> save login
  gophkeeper> list login
  gophkeeper> exit

  # Single commands
  gophkeeper register
  gophkeeper save login
  gophkeeper update login <id>
  gophkeeper get login <id>

  # Show version
  GOPHKEEPER_VERSION=1 gophkeeper`)
}

func (c *CLI) handleSave(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("save command requires type argument (login|binary|note|card)")
	}

	dataType := args[0]
	switch dataType {
	case "login":
		return c.recordHandler.SaveLogin(ctx)
	case "binary":
		return c.recordHandler.SaveBinary(ctx)
	case "note":
		return c.recordHandler.SaveNote(ctx)
	case "card":
		return c.recordHandler.SaveCard(ctx)
	default:
		return fmt.Errorf("unsupported data type: %s (supported: login|binary|note|card)", dataType)
	}
}

func (c *CLI) handleGet(ctx context.Context, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("get command requires type and id arguments")
	}

	dataType := args[0]
	id := args[1]

	switch dataType {
	case "login":
		return c.recordHandler.GetLogin(ctx, id)
	case "binary":
		return c.recordHandler.GetBinary(ctx, id)
	case "note":
		return c.recordHandler.GetNote(ctx, id)
	case "card":
		return c.recordHandler.GetCard(ctx, id)
	default:
		return fmt.Errorf("unsupported data type: %s (supported: login|binary|note|card)", dataType)
	}
}

func (c *CLI) handleList(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("list command requires type argument (login|binary|note|card)")
	}

	dataType := args[0]
	switch dataType {
	case "login":
		return c.recordHandler.ListLogins(ctx)
	case "binary":
		return c.recordHandler.ListBinaries(ctx)
	case "note":
		return c.recordHandler.ListNotes(ctx)
	case "card":
		return c.recordHandler.ListCards(ctx)
	default:
		return fmt.Errorf("unsupported data type: %s (supported: login|binary|note|card)", dataType)
	}
}

func (c *CLI) handleDelete(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("delete command requires id argument")
	}

	id := args[0]
	return c.recordHandler.Delete(ctx, id)
}

func (c *CLI) handleUpdate(ctx context.Context, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("update command requires type and id arguments")
	}
	dataType := args[0]
	id := args[1]
	switch dataType {
	case "login":
		return c.recordHandler.UpdateLogin(ctx, id)
	case "binary":
		return c.recordHandler.UpdateBinary(ctx, id)
	case "note":
		return c.recordHandler.UpdateNote(ctx, id)
	case "card":
		return c.recordHandler.UpdateCard(ctx, id)
	default:
		return fmt.Errorf("unsupported data type: %s (supported: login|binary|note|card)", dataType)
	}
}
