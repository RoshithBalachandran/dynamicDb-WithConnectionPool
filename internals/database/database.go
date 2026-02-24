package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/roshith/connectionPooling/internals/config"
	"github.com/roshith/connectionPooling/internals/models"
	"go.uber.org/fx"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Manager struct {
	mu     sync.Mutex
	db     *gorm.DB
	sqlDB  *sql.DB
	tenant string
	app    *config.AppConfig
	loader *config.TenantConfigLoader
}

func NewManager(app *config.AppConfig, loader *config.TenantConfigLoader, lc fx.Lifecycle) *Manager {
	m := &Manager{
		app:    app,
		loader: loader,
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			if m.sqlDB != nil {
				log.Printf("closing pool for tenant %s", m.tenant)
				return m.sqlDB.Close()
			}
			return nil
		},
	})

	return m
}

// GetDB returns the current tenant DB if tenant matches
func (m *Manager) GetDB(tenant string) (*gorm.DB, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.db == nil || m.tenant != tenant {
		return nil, fmt.Errorf("database not connected for tenant %s", tenant)
	}
	return m.db, nil
}

// ConnectTenant connects to a tenant DB dynamically
func (m *Manager) ConnectTenantDB(code string) (*gorm.DB, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// reuse if already connected
	if m.db != nil && m.tenant == code {
		log.Println("Reusing DB for tenant:", code)
		return m.db, nil
	}

	tc, err := m.loader.Load(code)
	if err != nil {
		return nil, fmt.Errorf("tenant code %s not found", code)
	}

	var dial gorm.Dialector

	switch tc.Driver {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			tc.User, tc.Pass, tc.Host, tc.Port, tc.DBName)
		dial = mysql.Open(dsn)

	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			tc.Host, tc.User, tc.Pass, tc.DBName, tc.Port,
		)
		dial = postgres.Open(dsn)

	default:
		return nil, fmt.Errorf("unsupported driver %s", tc.Driver)
	}

	db, err := gorm.Open(dial, &gorm.Config{})
	if err != nil {
		return nil, err
	}
	//creating connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to connect pool")
	}
	// pool config
	sqlDB.SetMaxOpenConns(m.app.MaxConn)
	sqlDB.SetMaxIdleConns(m.app.IdlConn)
	sqlDB.SetConnMaxLifetime(45 * time.Minute)
	//close old pool
	if m.sqlDB != nil {
		log.Printf("closing pool for tenant %s", m.tenant)
		_ = m.sqlDB.Close()
	}

	// migrate
	if err := db.AutoMigrate(&models.User{}, &models.TenantLog{}, models.LoginAttempt{}); err != nil {
		return nil, err
	}

	m.db = db
	m.sqlDB = sqlDB
	m.tenant = code

	log.Printf("Connected tenant %s | Pool: %+v", code, sqlDB.Stats())

	return db, nil
}
