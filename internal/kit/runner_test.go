package kit_test

import (
	"testing"

	"minimall-lab/internal/kit"
	userdb "minimall-lab/migrations/user_db"
)

func TestMySQLOptions(t *testing.T) {
	opts := userdb.AppOptions("configs/user-service.yml")
	if opts.ConfigPath != "configs/user-service.yml" {
		t.Fatalf("config path = %q", opts.ConfigPath)
	}
	if opts.MigrationFS == nil {
		t.Fatal("expected embedded migration FS")
	}
	if opts.MigrationPath != "." {
		t.Fatalf("migration path = %q", opts.MigrationPath)
	}
}

func TestConfigOptions(t *testing.T) {
	opts := kit.ConfigOptions("configs/user-service.yml")
	if opts.ConfigPath != "configs/user-service.yml" {
		t.Fatalf("config path = %q", opts.ConfigPath)
	}
	if opts.MigrationFS != nil {
		t.Fatal("expected no embedded migration FS")
	}
	if opts.MigrationPath != "" {
		t.Fatalf("migration path = %q", opts.MigrationPath)
	}
}

func TestMySQLConfigSingleDSN(t *testing.T) {
	cfg := kit.MySQLConfig{DSN: "mysql://user_db"}
	if cfg.DSN != "mysql://user_db" {
		t.Fatalf("dsn = %q", cfg.DSN)
	}
}
