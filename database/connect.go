package database

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const MAX_IDLE_CONNS_KEY string = "database_max_idle_conns"
const MAX_OPEN_CONNS_KEY string = "database_max_open_conns"
const MAX_CONN_LIFETIME_KEY string = "database_max_conn_lifetime"

const DATABASE_DRIVER_KEY string = "database_driver"
const DATABASE_DSN_KEY string = "database_dsn"

func getDialector(config *viper.Viper, dsn string) (gorm.Dialector, error) {
	config.SetDefault(DATABASE_DRIVER_KEY, "postgres")
	driver := strings.ToLower(config.GetString(DATABASE_DRIVER_KEY))

	switch driver {
	// TODO sqlite support
	case "postgres":
		return postgres.Open(dsn), nil
	default:
		return nil, fmt.Errorf("unrecognized database driver `%s`", driver)
	}
}

func Connect(config *viper.Viper) (*gorm.DB, error) {
	if !config.IsSet(DATABASE_DSN_KEY) {
		return nil, fmt.Errorf("required config value `%s` unset", DATABASE_DSN_KEY)
	}
	dsn := config.GetString(DATABASE_DSN_KEY)

	dialector, err := getDialector(config, dsn)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	config.SetDefault(MAX_IDLE_CONNS_KEY, 8)
	config.SetDefault(MAX_OPEN_CONNS_KEY, 32)
	config.SetDefault(MAX_CONN_LIFETIME_KEY, time.Hour)

	sqlDB.SetMaxIdleConns(config.GetInt(MAX_IDLE_CONNS_KEY))
	sqlDB.SetMaxOpenConns(config.GetInt(MAX_OPEN_CONNS_KEY))
	sqlDB.SetConnMaxLifetime(config.GetDuration(MAX_CONN_LIFETIME_KEY))

	return db, nil
}
