# ms-simon-movilidad — Backend IoT de Monitoreo de Flotas Vehiculares

Backend en **Go** para el monitoreo en tiempo real de flotas vehiculares IoT, diseñado con **Arquitectura Hexagonal (Ports & Adapters)**, **DDD** y principios **SOLID**, con **1 sola función por archivo** y separación estricta por capa y funcionalidad.

## Ecosistema de Repositorios (Simon Movilidad)

- **[ms-simon-movilidad](https://github.com/gmartine32/ms-simon-movilidad)** *(este repositorio)*: Backend en Go (Arquitectura Hexagonal, JWT HS256 manual, Argon2id, PostgreSQL, WebSockets RFC 6455).
- **[web-simon-movilidad](https://github.com/gmartine32/web-simon-movilidad)**: Frontend Web SPA (React 19, Vite 6, TypeScript, MapLibre GL JS, Recharts, Offline IndexedDB).
- **[mobile-simon-movilidad](https://github.com/gmartine32/mobile-simon-movilidad)**: App Móvil Nativa iOS/Android (React Native, Expo SDK 54, Apple/Google Maps, Push Notifications, Offline MMKV).

## Funcionalidades Principales

- **Autenticación y RBAC**: JWT implementado manualmente con HMAC-SHA256 (sin librerías JWT externas), contraseñas hasheadas con **Argon2id**, y roles `ADMIN`, `OPERATOR`, `VIEWER`.
- **Gestión de Flotas y Dispositivos**: registro/consulta de vehículos y dispositivos IoT, asociación y reemplazo transaccional manteniendo el historial completo.
- **Ingesta Idempotente de Telemetría**: `POST /api/v1/telemetry` con validación estricta, idempotencia por `event_id`, actualización O(1) de `vehicle_current_state` y lógica desacoplada del transporte (preparada para MQTT/mensajería).
- **Analítica Histórica**: `GET /api/v1/vehicles/:id/telemetry/history?range=1h|24h|7d` con series de velocidad, combustible, temperatura y umbral crítico (`critical_fuel_threshold_liters`).
- **Predicción de Combustible (Strategy) y Alertas**: cálculo de autonomía con historial reciente y fallback a consumo promedio, prevención de duplicados, auto-resolución al repostar y acceso estrictamente `ADMIN`.
- **WebSockets Multiplataforma (Web, Móviles y PC)**: RFC 6455 nativo con stdlib desacoplado vía `EventBus`, identificación por `client_id` + `client_type`, enrutamiento dirigido, heartbeat y expulsión de clientes lentos.
- **Privacidad**: enmascaramiento automático de `device_code` (`DEV-847291-XC54` → `DEV-****-XC54`) para roles no administradores en REST y WebSockets sin alterar la base de datos.

## Estructura del Proyecto

```text
ms-simon-movilidad/
├── domain/                         # Núcleo puro (solo stdlib Go)
│   ├── entities/                   # Entidades del dominio
│   ├── errors/                     # Errores sentinela
│   ├── events/                     # Eventos internos
│   ├── ports/                      # Contratos (application/ e infrastructure/)
│   ├── services/                   # Servicios de dominio (Strategy combustible, masking, health)
│   └── value_object/               # Role, ClientType, Coordinates, estados
├── application/
│   ├── use_case/{auth,vehicles,devices,telemetry,alerts,clients,events}/
│   └── service_application/{auth,vehicles,devices,telemetry,alerts,clients,notifications}/
├── infrastructure/
│   ├── db/postgres/{drivers,migrations}/  # Pool database/sql + migraciones SQL 0001..0006
│   ├── events/                            # EventBus Pub/Sub en memoria
│   ├── mappers/                           # Mappers SQL -> Dominio
│   ├── repositories_impl/{auth,vehicles,devices,telemetry,alerts,clients}/
│   └── security/                          # JWT HS256 manual y Argon2id
├── presentation/
│   ├── boostrap/                   # Servidor HTTP con timeouts, CORS y graceful shutdown
│   ├── container/                  # Inyección de dependencias explícita (IoTContainer)
│   ├── dtos/                       # Respuestas JSON
│   ├── handlers/{auth,vehicles,devices,telemetry,alerts,clients,notifications,websocket}/
│   ├── mappers/                    # Mappers Dominio -> DTO + enmascaramiento por rol
│   ├── middleware/                 # AuthJWT, RBAC, CORS, Validate*, Logger, Recovery
│   ├── routers/                    # Rutas separadas por responsabilidad (auth, vehicles, ...)
│   ├── schema/{auth,vehicles,devices,telemetry,clients,notifications}/
│   └── websocket/                  # Hub RFC 6455 concurrente y enrutamiento dirigido
├── test/                           # Suite de pruebas separada por capa y funcionalidad
├── docs/                           # Documentación técnica y funcional
└── main.go                         # Punto de entrada (env, PostgreSQL, AUTO_MIGRATE, servidor)
```

## Documentación

- [docs/functional/functional-overview.md](docs/functional/functional-overview.md): documentación funcional completa del sistema (módulos, reglas de negocio, RBAC, predicción, alertas, WebSockets y resiliencia offline).
- [API_CONTRACT.md](API_CONTRACT.md): contrato detallado de todos los endpoints REST, bodies y eventos WebSocket para integración con frontend.
- [DESIGN.md](DESIGN.md): arquitectura hexagonal, patrones de diseño, decisiones técnicas y trade-offs.
- [SETUP.md](SETUP.md): configuración de entorno, PostgreSQL, migraciones, ejecución local y pruebas.

## Inicio Rápido

```bash
cp .env.example .env
# Configurar CONNECTION_POSTGRESQL, AUTO_MIGRATE=true y JWT_SECRET (>= 32 chars)
go run main.go
```

```bash
go test -count=1 ./...
go vet ./...
```
