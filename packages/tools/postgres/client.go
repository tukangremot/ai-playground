package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Config holds connection settings for PostgreSQL.
type Config struct {
	DSN        string
	DriverName string
	Host       string
	Port       string
	User       string
	Password   string
	DBName     string
	Schema     string
	SSLMode    string
}

func (c Config) buildDSN() string {
	if c.DSN != "" {
		return c.DSN
	}
	host := c.Host
	if host == "" {
		host = "localhost"
	}
	port := c.Port
	if port == "" {
		port = "5432"
	}
	sslmode := c.SSLMode
	if sslmode == "" {
		sslmode = "disable"
	}
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, c.User, c.Password, c.DBName, sslmode,
	)
}

// Client wraps a PostgreSQL *sql.DB connection.
type Client struct {
	db *sql.DB
}

// NewClient opens a PostgreSQL connection using database/sql.
func NewClient(cfg Config) (*Client, error) {
	driver := cfg.DriverName
	if driver == "" {
		driver = "postgres"
	}
	db, err := sql.Open(driver, cfg.buildDSN())
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetConnMaxLifetime(5 * time.Minute)
	return &Client{db: db}, nil
}

// Close closes the underlying database connection.
func (c *Client) Close() error {
	if c.db == nil {
		return nil
	}
	return c.db.Close()
}

func (c *Client) ensureDB(ctx context.Context) (*sql.DB, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("postgres client is not initialized")
	}
	if err := c.db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return c.db, nil
}
