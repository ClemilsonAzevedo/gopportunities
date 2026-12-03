// Goportunities API oferece operações REST para gerenciar oportunidades de emprego.
//
// @title Goportunities API
// @version 1.0
// @description API REST para cadastro, consulta, atualização e exclusão de oportunidades de emprego.
// @BasePath /api/v1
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
