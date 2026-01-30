# Swagger / OpenAPI

La documentación se sirve en **http://localhost:8080/swagger/index.html** al ejecutar la API.

## Regenerar desde anotaciones

Si modificas los comentarios `@Summary`, `@Router`, etc. en los handlers o en `cmd/api/main.go`:

```bash
# Instalar CLI de swag (una vez)
go install github.com/swaggo/swag/cmd/swag@latest

# Generar docs (sobrescribe docs/docs.go, docs/swagger.json, docs/swagger.yaml)
swag init -g cmd/api/main.go --parseDependency --parseInternal
```

El archivo `docs/docs.go` también puede editarse a mano si prefieres mantener la spec aquí sin usar el CLI.
