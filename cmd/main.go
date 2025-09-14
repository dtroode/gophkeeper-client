package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	apiProto "github.com/dtroode/gophkeeper-api/proto"
	crypto "github.com/dtroode/gophkeeper-auth/crypto"
	"github.com/dtroode/gophkeeper-auth/scram"
	authServer "github.com/dtroode/gophkeeper-auth/server"
	authProto "github.com/dtroode/gophkeeper-auth/server/proto"
	"github.com/dtroode/gophkeeper-client/config"
	"github.com/dtroode/gophkeeper-client/internal/auth"
	"github.com/dtroode/gophkeeper-client/internal/cli"
	"github.com/dtroode/gophkeeper-client/internal/crypto/cipher"
	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/dtroode/gophkeeper-client/internal/model"
	apiServer "github.com/dtroode/gophkeeper-client/internal/server"
	"github.com/dtroode/gophkeeper-client/internal/service"
	"github.com/dtroode/gophkeeper-client/internal/service/encrypter"
	"github.com/dtroode/gophkeeper-client/internal/session"
	"github.com/dtroode/gophkeeper-client/pkg/workerpool"
	"google.golang.org/grpc"
)

var (
	buildVersion = "N/A" // set by ldflags
	buildDate    = "N/A" // set by ldflags
	buildCommit  = "N/A" // set by ldflags
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, os.Interrupt)
	defer stop()

	config, err := config.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	logger := logger.New(config.LogLevel)

	if config.ShowVersion {
		logAppVersion()
		return
	}

	authService, recordService, err := initServices(config, logger)
	if err != nil {
		log.Fatalf("Failed to initialize services: %v", err)
	}

	args := os.Args[1:]
	cliApp := cli.New(config, authService, recordService, logger)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := cliApp.Run(ctx, args); err != nil {
			log.Fatalf("Command failed: %v", err)
		}
	}()

	<-ctx.Done()
	logger.Info("received interruption signal, shutting down")
}

func logAppVersion() {
	fmt.Printf(`GophKeeper CLI
Version: %s
Build Date: %s
Build Commit: %s
`, buildVersion, buildDate, buildCommit)
}

func initServices(cfg *config.Config, logger *logger.Logger) (model.AuthService, model.RecordsService, error) {
	creds := apiServer.TransportCreds(cfg.ServerUseSSL)
	conn, err := grpc.NewClient(cfg.ServerAddr, grpc.WithTransportCredentials(creds))
	if err != nil {
		logger.Fatal("grpc dial failed", "error", err)
	}

	authClient := authProto.NewAuthClient(conn)

	serverConnector := authServer.NewConnector(authClient)
	cryptoStrategy := crypto.NewCryptoStrategy()
	protocol := scram.NewBaseClientProtocol(cryptoStrategy, serverConnector)
	baseAuth := service.NewAuth(protocol)

	apiClient := apiProto.NewAPIClient(conn)
	api := apiServer.NewAPI(apiClient)
	session := session.NewInMemory()
	apiAuth := apiServer.NewAPIAuthAdapter(api, session)

	pool := workerpool.NewPool(4, 0)
	pool.Start()

	cipherImpl := cipher.NewAES256()
	encr := encrypter.NewLocal(nil, cipherImpl)
	recordService := service.NewRecord(encr, apiAuth, pool, 1024*4)

	wrappedAuth := auth.NewAuthAdapter(baseAuth, session, encr)
	return wrappedAuth, recordService, nil
}
