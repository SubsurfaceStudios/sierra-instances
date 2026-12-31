package main

import (
	"fmt"

	"github.com/SubsurfaceStudios/sierra-instances/config"
	"github.com/SubsurfaceStudios/sierra-instances/database"
	"github.com/SubsurfaceStudios/sierra-instances/models"
)

func main() {
	config := config.GetConfig()
	db, err := database.Connect(config)

	if err != nil {
		panic(fmt.Errorf("unable to connect to database: %w", err))
	}

	err = db.AutoMigrate(&models.Account{})

	if err != nil {
		panic(fmt.Errorf("unable to run account migrations: %w", err))
	} else {
		fmt.Printf("successfully connected to database")
	}
}
