# CRZX E-Commerce API

Backend escrito en Go para una tienda en línea, construido con Gin, GORM y PostgreSQL. Expone un API REST que permite registrar y autenticar usuarios, gestionar perfiles, administrar catálogos (categorías/productos) con control de permisos por rol y soporta la futura subida de imágenes mediante proveedores intercambiables.

## Características principales

- Autenticación JWT con tokens de refresco persistidos y revocables (`/api/v1/auth/*`).
- Registro y perfil de usuario con roles `customer` y `admin`, incluyendo *middleware* para autorizar rutas protegidas.
- CRUD completo de categorías y productos con paginación, asociación de imágenes y banderas de activación.
- Arquitectura modular: servicios, DTOs, *handlers* y proveedores de subida desacoplados.
- Registro estructurado de eventos con `zerolog` y *middleware* de CORS listo para frontends públicos.

## Stack tecnológico

- Go 1.25+
- [Gin](https://github.com/gin-gonic/gin) como *framework* HTTP.
- [GORM](https://gorm.io/) con driver PostgreSQL.
- [Zerolog](https://github.com/rs/zerolog) para logging.
- `golang-jwt/jwt` para emisión y validación de tokens.
- Makefile y migraciones SQL administradas con [`golang-migrate`](https://github.com/golang-migrate/migrate).

## Requisitos previos

- Go 1.25 o superior
- PostgreSQL 13+ accesible desde la máquina donde corre el API
- `make` y la CLI de `golang-migrate` instalados si vas a aplicar migraciones

## Variables de entorno

Configura estas variables en `.env`, `.envrc` o tu gestor preferido antes de ejecutar el servicio:

| Variable | Valor por defecto | Descripción |
| --- | --- | --- |
| `APP_PORT` | `8080` | Puerto HTTP para el servidor Gin. |
| `GIN_MODE` | `debug` | Modo de ejecución (`debug`, `release`). |
| `DB_HOST` | `localhost` | Host de PostgreSQL. |
| `DB_PORT` | `5432` | Puerto de PostgreSQL. |
| `DB_USER` | `postgres` | Usuario de la base de datos. |
| `DB_PASSWORD` | `postgres` | Contraseña del usuario. |
| `DB_NAME` | `crzx-eccomerce` | Nombre de la base de datos. |
| `DB_SSLMODE` | `disable` | Modo SSL para la conexión. |
| `JWT_SECRET` | `tour-secret-key` | Clave usada para firmar tokens. Cambia este valor en producción. |
| `JWT_EXPIRES_IN` | `24h` | Vigencia del access token (usa duración válida de Go). |
| `REFRESH_TOKEN_EXPIRES_IN` | `720h` | Vigencia del refresh token. |
| `AWS_REGION` | `us-east-1` | Región base si usas proveedores S3. |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | `""` | Credenciales para el proveedor S3 (opcional). |
| `AWS_S3_BUCKET` / `AWS_S3_ENDPOINT` | `""` | Bucket/endpoint personalizado para subidas. |
| `UPLOAD_PATH` | `./uploads` | Carpeta local para almacenar archivos cuando se usa `LocalUploadProvider`. |
| `MAX_UPLOAD_SIZE` | `10485760` | Peso máximo por archivo (en bytes). |
| `DB_ADDR` | _sin valor_ | URL completa que usa `golang-migrate` en los comandos `make migrate-*`. |

> Nota: `DB_ADDR` no lo consume la aplicación, pero es necesario para los comandos `migrate-up`, `migrate-down` y `migration`.

## Puesta en marcha

```bash
git clone https://github.com/tikimcrzx723/crzx-eccomerce.git
cd crzx-eccomerce
go mod download
```

1. Ajusta tus variables de entorno.
2. Crea la base de datos en PostgreSQL (`createdb crzx-eccomerce`).
3. Ejecuta las migraciones:

```bash
export DB_ADDR="postgres://user:pass@localhost:5432/crzx-eccomerce?sslmode=disable"
make migrate-up
```

4. Levanta el API:

```bash
make run
# o
go run ./cmd/api
```

El servidor escuchará en `http://localhost:${APP_PORT}`; puedes validar con `GET /health`.

## Scripts disponibles

| Comando | Descripción |
| --- | --- |
| `make build` | Compila el binario en `./bin/app`. |
| `make run` / `make dev` | Inicia el servidor HTTP. |
| `make lint` | Ejecuta `golangci-lint`. |
| `make format` | Aplica `gofmt` y `goimports`. |
| `make migrate-up` | Aplica todas las migraciones pendientes. |
| `make migrate-down` | Revierte la última migración. |
| `make migration <name>` | Crea un nuevo par `up/down` en `db/migrations`. |

## Rutas del API

Todas las rutas viven bajo `/api/v1`. Los cuerpos y respuestas exactos están en `internal/dto`.

### Salud
- `GET /health` — Comprobación del servidor.

### Autenticación (`/auth`)
- `POST /register` — Alta de usuario (genera carrito automático).
- `POST /login` — Devuelve `access_token` y `refresh_token`.
- `POST /refresh` — Intercambia refresh token vigente por un par nuevo.
- `POST /logout` — Revoca el refresh token activo.

### Usuarios (`/users`)
- `GET /profile` — Requiere JWT. Devuelve el perfil del usuario autenticado.
- `PUT /profile` — Actualiza nombre, apellidos y teléfono.

### Categorías (`/categories`)
- `GET /categories` — Público, lista todas las categorías activas.
- `POST /`, `PUT /:id`, `DELETE /:id` — Requieren rol `admin`.

### Productos (`/products`)
- `GET /products?page=1&limit=10` — Público, con paginación y metadatos.
- `GET /products/:id` — Consulta individual.
- `POST /`, `PUT /:id`, `DELETE /:id` — Requieren rol `admin`.

## Estructura de carpetas

```
cmd/api           # Punto de entrada de la aplicación
internal/config   # Carga de configuración y helpers
internal/database # Conexión a PostgreSQL
internal/dto      # Request/response DTOs
internal/models   # Modelos GORM
internal/server   # Rutas, handlers y middlewares
internal/services # Lógica de negocio (auth, productos, usuarios, uploads)
internal/providers# Proveedores de subida (local, S3, etc.)
internal/utils    # Utilidades (JWT, respuestas HTTP, hashing)
db/migrations     # Migraciones SQL administradas por golang-migrate
```

## Próximos pasos sugeridos

- Completar `UploadService.UploadProductImage` e integrar un handler que permita subir imágenes asociadas a productos.
- Añadir pruebas unitarias de servicios y middlewares.
- Implementar endpoints para carritos, órdenes y pagos aprovechando los modelos ya definidos.

---

Si necesitas ampliar la documentación o automatizar despliegues (Docker, CI/CD), abre un issue o agrega tus notas aquí mismo.
