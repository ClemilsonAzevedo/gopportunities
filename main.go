package main

import (
	"github.com/clemilsonazevedo/gopportunities/config"
	r "github.com/clemilsonazevedo/gopportunities/router"
)

var (
	logger config.Logger
)

func main() {
	logger = *config.GetLogger()

	//Initialize Configs
	err := config.Init()
	if err != nil {
		logger.Errorf("Error initializing config: %v", err)
		return
	}

	// Initialize Router
	r.Initialize()
}
