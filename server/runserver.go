package server

import (
	"context"
	"os"
	"time"

	"github.com/ArcMutexFoo/api-template/database"
	"github.com/ArcMutexFoo/api-template/logging"
)

func Run() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	logger, _ := logging.NewLogger()

	_, _ = database.NewDb(ctx, logger, os.Getenv("DATABASE_URL"))

	e := Route(ctx, logger)

	err := e.Start(":8080")
	if err != nil {
		logger.Error("failed to start server")
	}

}
