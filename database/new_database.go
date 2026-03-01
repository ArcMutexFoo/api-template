package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func NewDb(ctx context.Context, logger *zap.Logger, connectionString string) (*pgxpool.Pool, error) {

	dbpool, err := pgxpool.New(ctx, connectionString)
	if err != nil {
		logger.Error("failed to connect to database")
		return nil, fmt.Errorf("error while connecting to database: %w", err)
	}

	defer dbpool.Close()

	err = dbpool.Ping(ctx)

	if err != nil {
		logger.Error("failed to ping database")
		return nil, fmt.Errorf("error while pinging database: %w", err)
	}

	logger.Info("connected to the database succssesfully")

	return dbpool, err
}
