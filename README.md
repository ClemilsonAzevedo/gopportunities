# Goportunities API

API REST desenvolvida em Go para cadastrar e gerenciar oportunidades de emprego. O projeto demonstra uma organização simples em camadas, persistência com SQLite e documentação interativa gerada a partir das anotações Swagger.

> Projeto de portfólio: exemplo de API backend com operações CRUD, validação de requisições, migração automática do banco e especificação OpenAPI.

## Sumário

- [Recursos](#recursos)
- [Tecnologias](#tecnologias)
- [Arquitetura](#arquitetura)
- [Requisitos](#requisitos)
- [Como executar](#como-executar)
- [Documentação da API](#documentação-da-api)
- [Comandos Make](#comandos-make)
- [Endpoints](#endpoints)
- [Modelo de oportunidade](#modelo-de-oportunidade)
- [Testes e build](#testes-e-build)
- [Limitações conhecidas](#limitações-conhecidas)

## Recursos

- Criar, consultar, listar, atualizar e excluir oportunidades.
- Armazenar os dados localmente em SQLite usando GORM.
- Criar o arquivo do banco e aplicar a migração do modelo na inicialização.
- Explorar os endpoints pela interface Swagger UI.

## Tecnologias

| Tecnologia | Uso |
| --- | --- |
| [Go](https://go.dev/) 1.23.2+ | Linguagem e runtime |
| [Gin](https://gin-gonic.com/) | Servidor HTTP e roteamento |
| [GORM](https://gorm.io/) | ORM e migrações |
| [SQLite](https://www.sqlite.org/) | Banco de dados local |
| [Swaggo](https://github.com/swaggo/swag) | Geração da especificação Swagger/OpenAPI e da interface web |

As versões das dependências Go estão fixadas em [`go.mod`](go.mod).

## Arquitetura

```text
.
├── config/       # Inicialização do SQLite, configuração e logger
├── docs/         # Especificação Swagger gerada (Go, JSON e YAML)
├── handler/      # Handlers HTTP, modelos de requisição e respostas
├── router/       # Registro das rotas e configuração do Swagger UI
├── schemas/      # Modelo de oportunidade persistido pelo GORM
├── go.mod        # Módulo Go e dependências diretas
├── go.sum        # Checksums das dependências
├── main.go       # Ponto de entrada da aplicação e metadados Swagger
├── makefile      # Atalhos para executar, compilar e gerar documentação
└── doc.md        # Guia rápido para a documentação
```

O fluxo de inicialização começa em `main.go`: configura o logger, inicializa o banco e suas migrações e, por fim, inicia o router Gin. Os handlers usam a conexão compartilhada configurada em `config/` e persistem oportunidades definidas em `schemas/`.

## Requisitos

- Go 1.23.2 ou superior.
- `make` é opcional; se for usar os atalhos do projeto, comece por `make help` para consultar os alvos disponíveis. Executar `make` sem alvo também exibe essa ajuda.
- O executável `swag` é necessário para regenerar a documentação. A interface Swagger já está integrada à aplicação.

## Como executar

Clone o repositório, baixe as dependências e inicie a API:

```bash
git clone https://github.com/ClemilsonAzevedo/gopportunities.git
cd gopportunities
go mod download
go run .
```

Por padrão, o Gin escuta em `http://localhost:8080`. Na primeira inicialização, a aplicação cria `./db/main.db` (e o diretório `db/`, se necessário) e executa `AutoMigrate` para o modelo de oportunidade. O diretório do banco é ignorado pelo Git.

Para iniciar a aplicação regenerando a especificação Swagger antes:

```bash
make help
make run-with-docs
```

Esse comando requer que `swag` esteja disponível no `PATH`. Para instalá-lo usando a versão declarada pelo projeto:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
```

## Documentação da API

Com a aplicação em execução, acesse a interface interativa em [`http://localhost:8080/swagger/index.html`](http://localhost:8080/swagger/index.html). A especificação gerada também está disponível em [`docs/swagger.json`](docs/swagger.json) e [`docs/swagger.yaml`](docs/swagger.yaml).

As anotações das operações ficam junto aos handlers. Para atualizar os arquivos de `docs/` depois de alterá-las, execute:

```bash
make help
make docs
```

## Comandos Make

O alvo padrão é `help`: tanto `make` quanto `make help` mostram a lista de comandos e uma breve descrição. Consulte essa ajuda antes de escolher um alvo:

```bash
make help
```

| Comando | Descrição |
| --- | --- |
| `make run` | Inicia a API sem regenerar a documentação Swagger. |
| `make run-with-docs` | Regenera a documentação e inicia a API; requer `swag` no `PATH`. |
| `make build` | Compila a API no arquivo `api-go`. |
| `make test` | Executa `go test ./...`. |
| `make docs` | Gera a especificação Swagger; requer `swag` no `PATH`. |
| `make clean` | Remove o executável compilado e os arquivos gerados em `docs/`. |

O nome do executável de build pode ser personalizado, por exemplo, com `make build APP_NAME=meu-app`.

## Endpoints

Todas as rotas de negócio usam o prefixo `/api/v1`.

| Método | Caminho | Descrição | Parâmetros |
| --- | --- | --- | --- |
| `POST` | `/api/v1/opening` | Cria uma oportunidade | JSON no corpo |
| `GET` | `/api/v1/opening?id={id}` | Consulta uma oportunidade | `id` na query string |
| `GET` | `/api/v1/openings` | Lista oportunidades | — |
| `PUT` | `/api/v1/opening?id={id}` | Atualiza uma oportunidade | `id` na query string e JSON no corpo |
| `DELETE` | `/api/v1/opening?id={id}` | Exclui uma oportunidade | `id` na query string |

Os retornos de sucesso usam um objeto com `message` e `data`. Os erros retornam `message` e `errorCode` (o código HTTP). Como o modelo persistido não define tags JSON próprias, os campos do objeto em `data` usam os nomes exportados de Go, como `ID`, `Role` e `CreatedAt`.

### Criar oportunidade

```bash
curl -i -X POST http://localhost:8080/api/v1/opening \
  -H 'Content-Type: application/json' \
  -d '{
    "role": "Desenvolvedor Go",
    "company": "Acme",
    "location": "São Paulo, SP",
    "remote": true,
    "link": "https://example.com/vaga",
    "salary": 8500
  }'
```

### Consultar e listar

```bash
curl 'http://localhost:8080/api/v1/opening?id=1'
curl http://localhost:8080/api/v1/openings
```

### Atualizar oportunidade

Envie no corpo os campos que deseja alterar e informe o identificador na query string:

```bash
curl -i -X PUT 'http://localhost:8080/api/v1/opening?id=1' \
  -H 'Content-Type: application/json' \
  -d '{"role": "Engenheiro de Software Go", "remote": false}'
```

### Excluir oportunidade

```bash
curl -i -X DELETE 'http://localhost:8080/api/v1/opening?id=1'
```

A exclusão usa o comportamento de soft delete do GORM; registros excluídos deixam de aparecer nas consultas padrão, mas não são removidos fisicamente do arquivo SQLite.

## Modelo de oportunidade

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `role` | string | Cargo ou função |
| `company` | string | Empresa contratante |
| `location` | string | Localidade da vaga |
| `remote` | boolean | Indica se a oportunidade é remota |
| `link` | string | Link associado à oportunidade |
| `salary` | integer (`int64`) | Salário informado |

O GORM também mantém `ID`, `CreatedAt`, `UpdatedAt` e `DeletedAt` no modelo.

## Testes e build

```bash
go test ./...
go build -o api-go .
```

O repositório não contém arquivos de teste no momento; `go test ./...` verifica que os pacotes compilam. Consulte `make help` para ver os alvos `make test` e `make build`.

## Limitações conhecidas

- Não há autenticação, autorização, paginação ou filtros de busca.
- O caminho do banco (`./db/main.db`) e a porta padrão (`:8080`) estão definidos no código; não há configuração por variáveis de ambiente.
- A validação de criação tem uma condição permissiva para campos incompletos, e a criação atualmente preenche `link` com o valor de `company`, mesmo recebendo o campo `link` no corpo. Esses pontos devem ser corrigidos antes de tratar a API como pronta para uso real.