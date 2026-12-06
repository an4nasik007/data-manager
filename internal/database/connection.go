package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
)

type Config struct {
	Host     string
	Port     string
	Database string
	User     string
	Password string
}

var conn *pgx.Conn

func Connect(cfg Config) error {
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	dsn := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			cfg.User, cfg.Password,
		),
		Host: net.JoinHostPort(cfg.Host, cfg.Port),
		Path: "/" + cfg.Database,
	}

	newConn, err := pgx.Connect(ctx, dsn.String())
	if err != nil {
		return fmt.Errorf(
			"соединение не установлено: %w", err,
		)
	}

	if err := newConn.Ping(ctx); err != nil {
		newConn.Close(context.Background())
		return err
	}

	Disconnect()
	conn = newConn

	return nil
}

func Disconnect() {
	if conn != nil {
		ctx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		conn.Close(ctx)
		conn = nil
	}
}

func IsConnected() bool {
	return conn != nil && !conn.IsClosed()
}

func GetConnection() *pgx.Conn {
	return conn
}
