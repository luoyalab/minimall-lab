//go:build integration

package integration_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"minimall-lab/internal/flashsale"
	"minimall-lab/internal/kit"
	flashsaledb "minimall-lab/migrations/flash_sale_db"
)

func openMySQLFromContainer(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()

	mysqlCtr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mysql:8.0",
			ExposedPorts: []string{"3306/tcp"},
			Env: map[string]string{
				"MYSQL_ROOT_PASSWORD": "pass",
				"MYSQL_DATABASE":      "flash_test",
			},
			WaitingFor: wait.ForLog("port: 3306").WithStartupTimeout(3 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Skipf("mysql testcontainer unavailable: %v", err)
	}
	t.Cleanup(func() { _ = mysqlCtr.Terminate(ctx) })

	host, err := mysqlCtr.Host(ctx)
	require.NoError(t, err)
	mapped, err := mysqlCtr.MappedPort(ctx, "3306")
	require.NoError(t, err)

	dsn := fmt.Sprintf("root:pass@tcp(%s:%s)/flash_test?parseTime=true&loc=Local", host, mapped.Port())
	db, err := kit.OpenMySQL(dsn)
	require.NoError(t, err)
	return db
}

func TestFlashSaleMySQL_CreateGetPublish(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	ctx := context.Background()

	db := openMySQLFromContainer(t)
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, kit.RunMigrations(db, flashsaledb.FS, "."))

	repo := flashsale.NewMySQLRepository(db)
	start := time.Now().Add(time.Minute)
	end := start.Add(2 * time.Hour)
	act := flashsale.Activity{
		ActivityID: "it_act_1",
		Title:      "Integration Flash",
		StartAt:    start,
		EndAt:      end,
		SKUs: []flashsale.ActivitySKU{{
			ProductID: "prd_it", FlashPriceCents: 9900, TotalQuota: 10, LimitPerUser: 2,
		}},
	}
	require.NoError(t, repo.CreateActivity(ctx, act))

	got, err := repo.GetActivity(ctx, act.ActivityID)
	require.NoError(t, err)
	assert.Equal(t, act.ActivityID, got.ActivityID)
	assert.Equal(t, flashsale.StatusDraft, got.Status)
	assert.Len(t, got.SKUs, 1)

	require.NoError(t, repo.PublishActivity(ctx, act.ActivityID))
	got, err = repo.GetActivity(ctx, act.ActivityID)
	require.NoError(t, err)
	assert.Equal(t, flashsale.StatusPublished, got.Status)
}
