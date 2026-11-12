// Command migrate runs the SQL migration files in internal/database/migrations
// and module schema migrations.
//
// Usage:
//
//	go run ./cmd/migrate up          # apply pending migrations
//	go run ./cmd/migrate down        # revert applied migrations (reverse order)
//	go run ./cmd/migrate reset       # down then up
//	go run ./cmd/migrate status      # list migrations + applied state
//	go run ./cmd/migrate new <name>  # scaffold timestamped up/down pair
package main

import (
	"fmt"
	"log"
	"os"

	"go-starter/internal/pkg/bus"
	"go-starter/internal/pkg/config"
	"go-starter/internal/pkg/database"
	"go-starter/internal/pkg/logger"
	"go-starter/internal/pkg/migrate"
	"go-starter/modules/auth"
	"go-starter/modules/health"
	roles "go-starter/modules/roles"
	user "go-starter/modules/users"

	"gorm.io/gorm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	if err := config.Initialize(); err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	dbModel := &database.DBModel{
		ServerMode:   config.GetString("SERVER_MODE"),
		Driver:       config.GetString("DB_DRIVER"),
		Host:         config.GetString("DB_HOST"),
		Port:         config.GetString("DB_PORT"),
		Name:         config.GetString("DB_NAME"),
		Username:     config.GetString("DB_USERNAME"),
		Password:     config.GetString("DB_PASSWORD"),
		MaxIdleConn:  config.GetInt("POOL_CONN_IDLE"),
		MaxOpenConn:  config.GetInt("POOL_CONN_MAX"),
		ConnLifeTime: config.GetInt("POOL_CONN_LIFETIME"),
	}
	db, errPtr := dbModel.OpenDB()
	if errPtr != nil {
		log.Fatalf("cannot connect to database: %v", *errPtr)
	}

	dir := migrate.DefaultDir
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if _, err := os.Stat("/app/" + dir); err == nil {
			dir = "/app/" + dir
		}
	}

	r := &migrate.Runner{
		DB:           db,
		Dir:          dir,
		Driver:       dbModel.Driver,
		SchemaPrefix: database.SchemaPrefix,
	}

	cmd := os.Args[1]
	switch cmd {
	case "up":
		errExit("migrate up (sql files)", r.Up())
		errExit("migrate up (modules)", runModuleMigrations(db))
	case "down":
		errExit("migrate down", r.Down())
	case "reset":
		errExit("migrate reset", r.Reset())
	case "status":
		errExit("migrate status", r.Status())
	case "new":
		name := ""
		if len(os.Args) >= 3 {
			name = os.Args[2]
		}
		errExit("migrate new", r.New(name))
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

func errExit(label string, err error) {
	if err != nil {
		log.Fatalf("%s failed: %v", label, err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  go run ./cmd/migrate up          apply pending migrations
  go run ./cmd/migrate down        revert applied migrations (reverse order)
  go run ./cmd/migrate reset       down then up
  go run ./cmd/migrate status      list migrations + applied state
  go run ./cmd/migrate new <name>  scaffold timestamped up/down pair`)
}

type migratableModule interface {
	Name() string
	Initialize(db *gorm.DB, log *logger.Logger, event *bus.EventBus) error
	Migrations() error
}

func runModuleMigrations(db *gorm.DB) error {
	logCfg := logger.DefaultConfig()
	logCfg.Level = logger.ErrorLevel
	appLogger, err := logger.NewLogger(logCfg, "migrate")
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	event := bus.NewEventBus()

	modules := []migratableModule{
		user.NewModule(),
		roles.NewModule(),
		auth.NewModule(),
		health.NewModule(),
	}

	for _, m := range modules {
		modLogger := appLogger.WithPrefix(m.Name())
		if err := m.Initialize(db, modLogger, event); err != nil {
			return fmt.Errorf("initialize module %s: %w", m.Name(), err)
		}
		if err := m.Migrations(); err != nil {
			return fmt.Errorf("migration for module %s: %w", m.Name(), err)
		}
	}
	return nil
}
