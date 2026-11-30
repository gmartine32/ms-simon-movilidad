# SETUP.md — Guía de Instalación, Configuración y Pruebas

## 1. Requisitos Previos (Sin Docker)

- **Go** `1.23+`
- **PostgreSQL** `15+` instalado localmente (con extensión `pgcrypto` disponible)
- `psql` (opcional, para cargar datos de prueba o ejecutar migraciones manualmente)

## 2. Base de Datos y Migraciones SQL

Crea la base de datos local:

```sql
CREATE DATABASE simon_movilidad;
```

Las migraciones SQL versionadas se encuentran embebidas en `infrastructure/db/postgres/migrations/`:
1. `0001_create_users_and_roles.sql` — Roles (`ADMIN`, `OPERATOR`, `VIEWER`) y usuarios (`users`).
2. `0002_create_vehicles.sql` — Flota de vehículos (`vehicles`).
3. `0003_create_devices_and_assignments.sql` — Dispositivos IoT (`devices`) e historial de asignaciones/reemplazos (`vehicle_device_assignments`).
4. `0004_create_telemetry_and_current_state.sql` — Historial de telemetría (`telemetry_events`) y estado actual O(1) (`vehicle_current_state`).
5. `0005_create_alerts.sql` — Alertas predictivas con índice único parcial para evitar duplicados (`alerts`).
6. `0006_create_client_endpoints_and_subscriptions.sql` — Identificadores multiplataforma (`client_endpoints`) y suscripciones (`client_subscriptions`).

### Ejecución automática (`AUTO_MIGRATE=true`)
Al arrancar `main.go` con `AUTO_MIGRATE=true`, `migrations.RunSQLMigrations` aplica automáticamente todas las migraciones pendientes dentro de transacciones SQL y registra cada versión en `schema_migrations`.

### Ejecución manual (opcional)
```bash
psql "$CONNECTION_POSTGRESQL" -f infrastructure/db/postgres/migrations/0001_create_users_and_roles.sql
psql "$CONNECTION_POSTGRESQL" -f infrastructure/db/postgres/migrations/0002_create_vehicles.sql
psql "$CONNECTION_POSTGRESQL" -f infrastructure/db/postgres/migrations/0003_create_devices_and_assignments.sql
psql "$CONNECTION_POSTGRESQL" -f infrastructure/db/postgres/migrations/0004_create_telemetry_and_current_state.sql
psql "$CONNECTION_POSTGRESQL" -f infrastructure/db/postgres/migrations/0005_create_alerts.sql
psql "$CONNECTION_POSTGRESQL" -f infrastructure/db/postgres/migrations/0006_create_client_endpoints_and_subscriptions.sql
```

## 3. Variables de Entorno

Copia `.env.example` a `.env` y configura:

| Variable | Obligatoria | Descripción | Ejemplo |
|----------|-------------|-------------|---------|
| `SERVER_PORT` | No | Puerto HTTP (default `:8080`) | `:8080` |
| `CONNECTION_POSTGRESQL` | **Sí** | DSN de PostgreSQL | `postgres://postgres:postgres@localhost:5432/simon_movilidad?sslmode=disable` |
| `AUTO_MIGRATE` | No | Ejecuta migraciones SQL al iniciar | `true` |
| `JWT_SECRET` | **Sí** | Secreto HMAC-SHA256 (mínimo 32 caracteres) | `mi-clave-super-secreta-de-mas-de-32-chars` |
| `JWT_ISSUER` | No | Claim `iss` del JWT | `ms-simon-movilidad` |
| `JWT_TTL_HOURS` | No | Vigencia del token en horas | `24` |
| `CORS_ORIGINS` | No | Orígenes permitidos separados por coma o `*` | `http://localhost:3000,http://localhost:5173` |
| `PRODUCTION` | No | Activa TLS (`true`/`false`) | `false` |
| `CERT_FILE` / `KEY_FILE` | Si `PRODUCTION=true` | Rutas a certificado y llave TLS | — |

## 4. Ejecución Local

```bash
go run main.go
```

Con recarga en caliente (`air`):

```bash
air
```

## 5. Pruebas y Verificación de Calidad

```bash
# Suite completa de pruebas unitarias, handlers y WebSockets
go test -v -count=1 ./...

# Detector de condiciones de carrera (en entornos amd64 con CGO_ENABLED=1)
go test -race ./...

# Análisis estático
go vet ./...

# Verificación de formato estándar
gofmt -l domain application infrastructure presentation test main.go
```

## 6. Pruebas Rápidas de Integración (REST y WebSockets)

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@simonmovilidad.com","password":"Admin123!"}'
```

### Ingesta de Telemetría (disparo de alerta predictiva `< 1h`)
```bash
curl -X POST http://localhost:8080/api/v1/telemetry \
  -H "Authorization: Bearer <TOKEN_ADMIN_O_OPERATOR>" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "DEV-847291-XC54",
    "event_id": "tel-demo-alert-001",
    "latitude": 4.7110,
    "longitude": -74.0450,
    "speed_kmh": 54.5,
    "fuel_level": 4.2,
    "temperature": 81.0,
    "recorded_at": "2026-11-29T12:00:00Z"
  }'
```

### Conexión WebSocket Multiplataforma
- **Web**: `ws://localhost:8080/api/v1/ws?token=<JWT>&client_id=cli-web-bog-laura-9f3a&client_type=WEB`
- **PC / Móvil / Dispositivo**: `ws://localhost:8080/api/v1/ws` con headers `Authorization: Bearer <JWT>`, `X-Client-ID: cli-mob-ios-andres-4c7e`, `X-Client-Type: MOBILE` (o `DESKTOP`, `IOT_DEVICE`).
