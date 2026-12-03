# Documentação do Goportunities

O guia completo do projeto, com arquitetura, instruções de execução, endpoints, exemplos de requisição e limitações conhecidas está no [README.md](README.md).

## API interativa

Com a aplicação iniciada, acesse a interface Swagger UI em `http://localhost:8080/swagger/index.html`. Os arquivos OpenAPI gerados ficam em `docs/swagger.json` e `docs/swagger.yaml`.

## Atualizar o Swagger

Consulte primeiro os comandos e suas descrições com `make help` (também é o comportamento de `make` sem alvo). As anotações das operações estão nos handlers. Com o executável `swag` instalado, regenere os arquivos usando:

```bash
make help
make docs
```
