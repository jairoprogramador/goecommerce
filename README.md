# Go E-commerce

API REST de prototipo mini e-commerce en Go con Gin. Incluye productos, pedidos, Idempotency Key, Swagger y persistencia en memoria o Postgres.

---

## Requisitos previos e instalación de dependencias

Para que el proyecto funcione sin errores al ejecutar o al hacer `go test`, necesitas:

- **Go 1.21+** instalado ([golang.org/dl](https://go.dev/dl/)).
- **Docker** (opcional), solo si vas a usar Postgres.

### Descargar dependencias del proyecto

En la **raíz del proyecto** ejecuta:

```bash
go mod download
```

o, para descargar y ajustar `go.mod` / `go.sum`:

```bash
go mod tidy
```

Así se descargan todas las dependencias declaradas en `go.mod` (Gin, pgx, swaggo, uuid, etc.). Si se clona el repo y no ha ejecutado esto, `go run` o `go test` pueden fallar al no encontrar paquetes. **Siempre ejecuta `go mod tidy` (o al menos `go mod download`) después de clonar.**

---

## Cómo ejecutar el proyecto

### 1. Configuración de la base de datos

La API puede usar **Postgres** o **memoria**. Si defines `DATABASE_URL`, se usa Postgres; si no, se usa memoria (no hace falta instalar nada).

#### Postgres con Docker (un comando)

```bash
docker run -d \
  --name goecommerce-postgres \
  -e POSTGRES_USER=goecommerce \
  -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=goecommerce \
  -p 5432:5432 \
  postgres:16-alpine
```

- **Usuario:** `goecommerce` 
- **Contraseña:** `secret` 
- **Base de datos:** `goecommerce` 
- **Puerto:** `5432`

#### Comprobar que Postgres está en marcha

```bash
docker ps
```

Deberías ver el contenedor `goecommerce-postgres` en ejecución.

#### Cadena de conexión (DATABASE_URL)

Formato:

```
postgres://USUARIO:CONTRASEÑA@HOST:PUERTO/NOMBRE_BD?sslmode=disable
```

Con los valores anteriores:

```
postgres://goecommerce:secret@localhost:5432/goecommerce?sslmode=disable
```

Define la variable de entorno antes de arrancar la API:

- **Linux / macOS:**

  ```bash
  export DATABASE_URL="postgres://goecommerce:secret@localhost:5432/goecommerce?sslmode=disable"
  ```

- **Windows (CMD):** crea la variable de entorno `DATABASE_URL` con ese valor.

Cuando la API arranca **con** `DATABASE_URL`, aplica las migraciones embebidas (tablas `products`, `orders`, `order_items`) y usa Postgres. **Sin** `DATABASE_URL`, usa persistencia en memoria y no requiere Docker ni base de datos.


---

### 2. Ejecutar la API

Desde la **raíz del proyecto**:

```bash
go run ./cmd/api
```

La API queda disponible en **http://localhost:8080**.

- Con Postgres configurado verás en log: `usando Postgres`.
- Sin `DATABASE_URL` verás: `usando persistencia en memoria`.

---

## Tests

### Ejecutar todos los tests

Desde la raíz del proyecto:

```bash
go test ./...
```

### Ejecutar tests por carpetas

Puedes limitar los tests a un paquete o árbol de paquetes:

```bash
# Solo dominio (product + pedido)
go test ./internal/domain/...

# Solo capa de aplicación
go test ./internal/application/...

# Solo handlers HTTP
go test ./internal/infrastructure/http/handlers/...

# Solo persistencia (memory/postgres si hubiera tests)
go test ./internal/infrastructure/persistence/...
```

Para salida más detallada usa `-v`:

```bash
go test ./... -v
```

---

## Swagger / OpenAPI

Con la API en marcha, la documentación interactiva está en:

**http://localhost:8080/swagger/index.html**

Ahí puedes probar los endpoints (productos y pedidos) desde el navegador.

---

## Arquitectura

El proyecto organiza el código en tres capas principales dentro de `internal/`:

### Domain (`internal/domain/`)

- **Qué es:** el núcleo del negocio. Contiene entidades, reglas de dominio, errores tipados e **interfaces** de repositorios (contratos), sin implementaciones concretas.
- **Objetivo:** que el dominio sea lo más **independiente posible**. No depende de HTTP, de bases de datos ni de frameworks. Así la lógica de negocio es estable y testeable sin infraestructura.
- **Ejemplo:** `product`, `pedido`.

### Application (`internal/application/`)

- **Qué es:** orquestador de **casos de uso**. Coordina el flujo: recibe datos, usa entidades y repositorios, y devuelve resultados o errores de dominio.
- **Depende de:** dominio (entidades e interfaces) e **infraestructura** (implementaciones concretas de repositorios se inyectan desde fuera).
- **Objetivo:** un caso de uso por flujo (crear producto, crear pedido, listar, etc.) y que toda la lógica de orquestación esté aquí, no en handlers ni en el dominio.
- **Ejemplo:** `CreatePedido(repo, productRepo, items)` valida stock, descuenta y persiste; si falla, hace rollback.

### Infrastructure (`internal/infrastructure/`)

- **Qué es:** código de “bajo nivel” que **implementa** los contratos que usa la aplicación y el dominio. No contiene reglas de negocio; se adapta a tecnologías externas.
- **Incluye:**
  - **HTTP:** handlers Gin, router, middleware (logging), mapeo de errores a códigos HTTP.
  - **Persistencia:** implementaciones en memoria y Postgres de los repositorios definidos en el dominio.
  - **Otros:** idempotencia, logging, etc.
- **Objetivo:** poder cambiar base de datos, framework web o detalles técnicos sin tocar dominio ni casos de uso.

Resumen de dependencias: **Infrastructure → Application → Domain**. El dominio no importa nada de `application` ni de `infrastructure`; la aplicación depende del dominio y recibe la infraestructura por inyección.
