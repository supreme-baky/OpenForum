package database

import (
	"log/slog"
	"testing"

	"1337b04rd/config"

	database "1337b04rd/internal/adapters/database/postgres"

	_ "github.com/lib/pq"
)

func TestNewPostgresConnection(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.DatabaseConfig
		wantErr bool
	}{
		{
			name: "invalid DSN",
			cfg: &config.DatabaseConfig{
				Host:   "%%%", // invalid host to break DSN
				Port:   5432,
				User:   "test",
				DBName: "testdb",
			},
			wantErr: true,
		},
		{
			name: "unreachable database",
			cfg: &config.DatabaseConfig{
				Host:   "127.0.0.1",
				Port:   65432, // closed port
				User:   "test",
				DBName: "testdb",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := slog.Default()

			db, err := database.NewPostgresConnection(tt.cfg, logger)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewPostgresConnection() error = %v, wantErr %v", err, tt.wantErr)
			}

			// if success ever expected, check db != nil
			if !tt.wantErr && db == nil {
				t.Error("expected non-nil DB on success")
			}
		})
	}
}
