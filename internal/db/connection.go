package db

import (
	"fmt"
	"log"
	"sync"

	"github.com/frankillin/accessra-api-go/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	ManagementDB *gorm.DB
	TenantsDB    *gorm.DB
)

func Init(cfg *config.Config) {
	// 1. Ensure Databases Exist (Pre-flight check)
	ensureDBExists(cfg, cfg.DBManagementName)
	//ensureDBExists(cfg, cfg.DBTenantsName)

	var err error
	ManagementDB, err = connect(cfg, cfg.DBManagementName)
	if err != nil {
		log.Fatalf("Failed to connect to management database: %v", err)
	}
	log.Println("Connected to Management Database")

	// TenantsDB, err = connect(cfg, cfg.DBTenantsName)
	// if err != nil {
	// 	log.Fatalf("Failed to connect to tenants database: %v", err)
	// }
	// log.Println("Connected to Tenants Database")
}

func ensureDBExists(cfg *config.Config, dbName string) {
	if err := ProvisionDatabase(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, dbName); err != nil {
		log.Fatalf("Failed to ensure database '%s' exists: %v", dbName, err)
	}
}

// ProvisionDatabase checks if a database exists on the target server and creates it if not.
// It also enables the uuid-ossp extension.
func ProvisionDatabase(host, port, user, password, dbName string) error {
	// Connect to default 'postgres' database to check/create other DBs
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=postgres port=%s sslmode=disable TimeZone=UTC",
		host, user, password, port)
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("could not connect to 'postgres' database: %w", err)
	}
	
	// Check if DB exists
	var exists bool
	checkQuery := fmt.Sprintf("SELECT EXISTS(SELECT datname FROM pg_catalog.pg_database WHERE datname = '%s')", dbName)
	if err := db.Raw(checkQuery).Scan(&exists).Error; err != nil {
		return fmt.Errorf("could not check if database '%s' exists: %w", dbName, err)
	}

	if !exists {
		log.Printf("Database '%s' does not exist. Creating...", dbName)
		// CREATE DATABASE cannot run directly in a transaction block in some drivers/versions, 
		// but GORM Exec should handle it if not inside .Transaction().
		if err := db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName)).Error; err != nil {
			return fmt.Errorf("failed to create database '%s': %w", dbName, err)
		}
		log.Printf("Database '%s' created successfully.", dbName)

		// Connect to the new database to create the extension
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
			host, user, password, dbName, port)

		newDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			return fmt.Errorf("could not connect to new database '%s' to create extension: %w", dbName, err)
		}
		
		if sqlDB, err := newDB.DB(); err == nil {
			defer sqlDB.Close()
		}

		if err := newDB.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`).Error; err != nil {
			return fmt.Errorf("failed to create uuid-ossp extension in '%s': %w", dbName, err)
		}
		log.Printf("Extension 'uuid-ossp' created successfully in '%s'.", dbName)
	}
	return nil
}

func connect(cfg *config.Config, dbName string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, dbName, cfg.DBPort)

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}


func GetManagementDB() *gorm.DB {
	return ManagementDB
}



func GetTenantDB(schema string) *gorm.DB {
	// Legacy helper using default TenantsDB
	return TenantsDB.Session(&gorm.Session{
		PrepareStmt: true,
		QueryFields: true,
	}).Exec(fmt.Sprintf("SET search_path TO %s, public", schema))
}

type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Name     string `json:"name"`
	SSLMode  string `json:"ssl_mode"`
}

// Pool for handling multiple database connections
type ConnectionManager struct {
	connections sync.Map // Map[string]*gorm.DB
}

var (
	connManager = &ConnectionManager{}
)

// GetInternalDB returns a DB connection based on the configuration.
// It manages a pool of connections keyed by a unique hash of the config.
func (cm *ConnectionManager) GetInternalDB(cfg *config.Config, dbConfig DatabaseConfig) (*gorm.DB, error) {
	// 1. Determine key for pooling (Host + Port + DBName + User)
	host := dbConfig.Host
	if host == "" { host = cfg.DBHost } // Default to global if empty
	
	port := dbConfig.Port
	if port == "" { port = cfg.DBPort }

	user := dbConfig.User
	if user == "" { user = cfg.DBUser }

	password := dbConfig.Password
	if password == "" { password = cfg.DBPassword }

	name := dbConfig.Name
	// if name == "" { name = cfg.DBTenantsName }
	
	key := fmt.Sprintf("%s|%s|%s|%s", host, port, name, user)

	// 2. Check if connection exists
	if val, ok := cm.connections.Load(key); ok {
		return val.(*gorm.DB), nil
	}

	// 3. Connect if not exists
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, name, port)
	
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 4. Store and return
	cm.connections.Store(key, conn)
	return conn, nil
}

// GetTenantDB now needs context or config to know WHICH server to connect to.
// However, sticking to the existing signature for backward compat or updating it?
// The plan says: "Inject the specific *gorm.DB instance into echo.Context". 
// So GetTenantDB might be deprecated for per-request usage in Controllers, 
// OR we update it to use the stored instance if we pass it around.

// New helper for Middleware to use
func GetConnectionManager() *ConnectionManager {
	return connManager
}

