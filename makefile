.DEFAULT_GOAL := help

APP_NAME ?= api-go
SWAG_FLAGS := --parseDependencyLevel 1 --propertyStrategy pascalcase

.PHONY: help run run-with-docs build test docs clean

help: ## Lista os comandos disponíveis (alvo padrão).
	@awk 'BEGIN { FS = ":.*## " } /^[a-zA-Z_-]+:.*## / { printf "  %-16s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf '\nOs alvos docs e run-with-docs requerem o executável swag no PATH.\n'

run: ## Inicia a API sem regenerar a documentação Swagger.
	@go run .

run-with-docs: ## Regenera a documentação Swagger e inicia a API.
	@swag init $(SWAG_FLAGS)
	@go run .

build: ## Compila a API no executável definido por APP_NAME.
	@go build -o $(APP_NAME) .

test: ## Executa os testes de todos os pacotes Go.
	@go test ./...

docs: ## Gera os arquivos Swagger a partir das anotações do código.
	@swag init $(SWAG_FLAGS)

clean: ## Remove o executável compilado e os arquivos Swagger gerados.
	@rm -f $(APP_NAME)
	@rm -rf ./docs
