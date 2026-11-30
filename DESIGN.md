# DESIGN.md — Plataforma IoT de Monitoreo Vehicular (`ms-simon-movilidad`)

## 1. Arquitectura General

El sistema implementa **Arquitectura Hexagonal (Ports & Adapters)** y **DDD** respetando estrictamente la estructura de capas del repositorio:

```text
Presentation (HTTP/Gin, RFC 6455 WebSockets, DTOs, Schemas, Mappers, Middlewares, IoTContainer)
        │
        ▼
Application  (Services de orquestación → Casos de Uso atómicos de 1 repositorio)
        │
        ▼
Domain       (Entidades puras, Value Objects, Servicios de Dominio, Eventos, Puertos/Interfaces)
        ▲
        │ implementa puertos
Infrastructure (PostgreSQL nativo database/sql + pgx/v5/stdlib, Migraciones SQL, Mappers DB, JWT HS256 manual, Argon2id, EventBus)
```

### Reglas Arquitectónicas Aplicadas
1. **1 sola función por archivo** en todos los componentes implementados.
2. **Jerarquía de llamadas estricta**:
   - `Handler` → `Service` (+ `presentation/mappers`)
   - `Service` (`application/service_application/`) → 1 o varios `Service`s / `UseCase`s / `Domain Services`
   - `UseCase` (`application/use_case/`) → **exclusivamente 1 repositorio/puerto de infraestructura**
   - `Repository` (`infrastructure/repositories_impl/`) → **exclusivamente SQL (`*sql.DB`) o protocolos externos**
   - `Mappers` → **exclusivamente en `presentation/mappers/` y `infrastructure/mappers/`**
3. **Independencia del dominio**: `domain/` importa únicamente la librería estándar de Go.
4. **Inyección de dependencias explícita**: `presentation/container/iot_container.go` construye todo el grafo sin variables globales mutables.

---

## 2. Patrones de Diseño y Principios SOLID

| Patrón | Ubicación | Justificación |
|--------|-----------|---------------|
| **Repository** | `domain/ports/infrastructure/` + `infrastructure/repositories_impl/` | Desacopla la persistencia SQL nativa (`database/sql`) del dominio y aplicación. |
| **Strategy** | `domain/services/fuel_autonomy_strategy.go` | Permite intercambiar algoritmos de predicción de autonomía (`RecentHistoryAutonomyStrategy` con fallback a `BaseConsumptionAutonomyStrategy`) sin modificar `IngestTelemetryService`. |
| **Adapter** | `infrastructure/security/`, `infrastructure/db/postgres/drivers/` | Adapta Argon2id, JWT HS256 manual y `database/sql` a puertos del dominio. |
| **Domain Services** | `domain/services/` | Encapsula lógica pura sin estado: cálculo de autonomía, evaluación de salud (`NORMAL`/`LOW_FUEL`/`CRITICAL_ALERT`) y enmascaramiento de `device_code` (`DEV-123456-XC54` → `DEV-****-XC54`). |
| **Value Objects** | `domain/value_object/` | Inmutables y autovalidables: `Role`, `ClientType`, `Coordinates`, `ConnectionStatus`, `HealthStatus`, `AlertStatus`. |
| **Publisher / Subscriber** | `infrastructure/events/` + `presentation/websocket/` | Desacopla completamente la ingesta de telemetría y alertas del transporte WebSocket. |

---

## 3. Flujos Principales

### 3.1 Autenticación y Autorización (JWT Manual + Argon2id + RBAC)
- Contraseñas hasheadas con **Argon2id** (`m=64MB, t=1, p=4`, salt criptográfico de 16 bytes, formato PHC) y verificadas con `subtle.ConstantTimeCompare`.
- **JWT HMAC-SHA256 manual**: codificación `base64.RawURLEncoding`, verificación estricta de `alg == "HS256"` (rechaza `none` u otros), firma comparada en tiempo constante y validación de `exp` en UTC.
- **RBAC**: roles `ADMIN`, `OPERATOR` y `VIEWER`. Las alertas predictivas (`GET /api/v1/alerts`, `PATCH /api/v1/alerts/:id/resolve` y eventos WS `alert_triggered`/`alert_resolved`) están restringidas estrictamente a `ADMIN`.

### 3.2 Ingesta de Telemetría e Idempotencia
1. `POST /api/v1/telemetry` valida el payload y construye una entidad pura `TelemetryReading` (independiente de HTTP para futuras integraciones MQTT).
2. `InsertTelemetryIdempotentRepository` usa `INSERT ... ON CONFLICT (event_id) DO NOTHING`: si `event_id` ya existe, responde `200 OK` con `duplicate: true` sin generar alertas ni eventos duplicados.
3. Calcula autonomía con `RecentHistoryAutonomyStrategy` (ignora repostajes donde sube el combustible y evita divisiones por cero).
4. Si `autonomy_hours < 1.0` y no hay alerta activa → crea alerta `LOW_FUEL_AUTONOMY` (protegida además por índice único parcial en PostgreSQL). Si se recupera (`>= 1.0h`), resuelve la alerta automáticamente.
5. Actualiza `vehicle_current_state` (lectura O(1) para el Mapa en Vivo y caché offline) y publica eventos internos al `EventBus`.

### 3.3 WebSockets Multiplataforma (Web, Móviles/Dispositivos y PC)
- Implementación **RFC 6455** con stdlib de Go (sin dependencias externas), con heartbeat (`Ping`/`Pong`), deadlines y desconexión de clientes lentos sin bloquear el `Hub`.
- Cada cliente se identifica mediante `client_id` + `client_type` (`WEB`, `MOBILE`, `DESKTOP`, `IOT_DEVICE`) + `user_id` (soportando headers `Authorization`/`X-Client-ID`/`X-Client-Type` para PC/dispositivos y query params `?token=...&client_id=...&client_type=WEB` para navegadores).
- Enrutamiento dirigido por `client_id`, `user_id`, `client_type` o suscripciones a `vehicle_ids`/`device_ids`, aplicando **enmascaramiento de `device_code` por rol** en cada envío.

---

## 4. Trade-offs
- **SQL nativo (`database/sql`) vs ORM**: mayor control sobre transacciones, índices parciales, `ON CONFLICT` y rendimiento en tablas de telemetría de alto volumen, a cambio de SQL explícito.
- **EventBus en memoria**: latencia mínima y cero infraestructura adicional para una instancia; al estar detrás de puertos (`EventPublisher`/`EventSubscriber`), puede sustituirse por NATS/Kafka/Redis sin tocar `application/` ni `domain/`.
- **1 función por archivo**: maximiza cohesión, legibilidad en diffs y respeto a SRP, aumentando el número de archivos pequeños.
