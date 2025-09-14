package cli

import (
	"context"
	"testing"

	"github.com/dtroode/gophkeeper-client/config"
	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	cfg := &config.Config{}
	logger := logger.New(0)

	cli := New(cfg, nil, nil, logger)

	assert.NotNil(t, cli)
	assert.Equal(t, cfg, cli.config)
	assert.NotNil(t, cli.authHandler)
	assert.NotNil(t, cli.recordHandler)
}

func TestCLI_Structure(t *testing.T) {
	cfg := &config.Config{}

	cli := &CLI{
		config:        cfg,
		authHandler:   nil,
		recordHandler: nil,
	}

	assert.NotNil(t, cli)
	assert.Equal(t, cfg, cli.config)
	assert.Nil(t, cli.authHandler)
	assert.Nil(t, cli.recordHandler)
}

func TestCLI_Run_WithArgs(t *testing.T) {
	cfg := &config.Config{}
	logger := logger.New(0)
	cli := New(cfg, nil, nil, logger)

	ctx := context.Background()
	args := []string{"unknown-command"}

	err := cli.Run(ctx, args)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
}

func TestCLI_ExecuteCommand_UnknownCommand(t *testing.T) {
	cfg := &config.Config{}
	logger := logger.New(0)
	cli := New(cfg, nil, nil, logger)

	ctx := context.Background()
	args := []string{"unknown-command"}

	err := cli.executeCommand(ctx, args)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
}

func TestCLI_ExecuteCommand_EmptyArgs(t *testing.T) {
	cfg := &config.Config{}
	logger := logger.New(0)
	cli := New(cfg, nil, nil, logger)

	ctx := context.Background()
	args := []string{""}

	err := cli.executeCommand(ctx, args)
	require.Error(t, err)
}

// Тест для проверки структуры команд
func TestCLI_CommandStructure(t *testing.T) {
	cfg := &config.Config{}
	logger := logger.New(0)
	cli := New(cfg, nil, nil, logger)

	// Проверяем, что CLI создается с правильной структурой
	assert.NotNil(t, cli.config)
	assert.NotNil(t, cli.authHandler)
	assert.NotNil(t, cli.recordHandler)
}
