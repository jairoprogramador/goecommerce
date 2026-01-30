# Postgres en Docker y conexión desde el proyecto

Este README explica cómo levantar PostgreSQL con Docker y conectar la API de este proyecto.

---

## 1. Crear y levantar Postgres con Docker


```bash
docker run -d \
  --name goecommerce-postgres \
  -e POSTGRES_USER=goecommerce \
  -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=goecommerce \
  -p 5432:5432 \
  postgres:16-alpine
```

- **Nombre del contenedor:** `goecommerce-postgres`
- **Usuario:** `goecommerce`
- **Contraseña:** `secret`
- **Base de datos:** `goecommerce`
- **Puerto:** `5432` (accesible en `localhost:5432`)

## 2. Comprobar que Postgres está en marcha

Ejecutar lo siguiente:

```bash
docker ps
```

Se debería ver el contenedor `goecommerce-postgres` en ejecución.

## 3. Probar conexión

Ejecutar lo siguiente:

```bash
docker exec -it goecommerce-postgres psql -U goecommerce -d goecommerce -c "SELECT 1"
```

Se deberia ver similar a:

```bash
merce -c "SELECT 1"
 ?column?
----------
        1
(1 row)

```

## 4. Cadena de conexión (DATABASE_URL)

Formato típico:

```
postgres://USUARIO:CONTRASEÑA@HOST:PUERTO/NOMBRE_BD?sslmode=disable
```

Con los valores del paso 1:

```
postgres://goecommerce:secret@localhost:5432/goecommerce?sslmode=disable
```



## 5. Conectar la API

### Variables de entorno

Define `DATABASE_URL` antes de ejecutar la API.

**Linux / macOS (terminal):**

```bash
export DATABASE_URL="postgres://goecommerce:secret@localhost:5432/goecommerce?sslmode=disable"
go run ./cmd/api
```

**Windows**

Crear la variable de entorno

```
DATABASE_URL=postgres://goecommerce:secret@localhost:5432/goecommerce?sslmode=disable
```
