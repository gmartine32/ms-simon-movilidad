# Documentación Funcional — Plataforma IoT de Monitoreo Vehicular (`ms-simon-movilidad`)

## 1. Propósito del Sistema

`ms-simon-movilidad` es el backend de monitoreo en tiempo real para flotas vehiculares equipadas con dispositivos telemáticos IoT. Permite gestionar vehículos y dispositivos, ingestar telemetría de forma idempotente, predecir autonomía de combustible, generar y resolver alertas predictivas, y distribuir actualizaciones en tiempo real a clientes **Web**, **Móviles** y **PC/Desktop** mediante WebSockets.

---

## 2. Actores, Roles y Matriz de Permisos (RBAC)

| Rol | Descripción | Permisos clave | Visibilidad de `device_code` | Acceso a Alertas (REST y WS) |
|-----|-------------|----------------|------------------------------|------------------------------|
| `ADMIN` | Administrador de la torre de control | Gestión completa de usuarios, flota, dispositivos, telemetría, notificaciones y alertas | Completo (`DEV-847291-XC54`) | **Sí** (`GET`, `PATCH /resolve`, eventos WS `alert_triggered`/`alert_resolved`) |
| `OPERATOR` | Operador logístico de flota | Crear/consultar vehículos y dispositivos, asignar/reemplazar dispositivos, ingestar telemetría, enviar notificaciones | Enmascarado (`DEV-****-XC54`) | **No** (`403 Forbidden`, bloqueado en WS) |
| `VIEWER` | Analista / monitor de solo lectura | Consultar vehículos, última telemetría, historial de dispositivos y analítica histórica | Enmascarado (`DEV-****-XC54`) | **No** (`403 Forbidden`, bloqueado en WS) |

---

## 3. Módulos Funcionales y Reglas de Negocio

### 3.1 Autenticación y Seguridad
- **Login (`POST /api/v1/auth/login`)**: valida correo y contraseña contra hashes **Argon2id** en tiempo constante y emite un token **JWT HS256** generado manualmente (sin librerías JWT externas).
- **Registro (`POST /api/v1/auth/register`)**: restringido a `ADMIN`; asigna rol válido (`ADMIN`, `OPERATOR`, `VIEWER`).
- **Privacidad**: el enmascaramiento de `device_code` (`DEV-847291-XC54` → `DEV-****-XC54`) se ejecuta en los mappers de presentación y en el serializador WebSocket, sin alterar nunca los datos almacenados en PostgreSQL.

### 3.2 Gestión de Flotas y Dispositivos
- **Vehículos**: registran placa única, marca, modelo, año, capacidad del tanque en litros (`> 0`) y consumo promedio (`L/h`).
- **Dispositivos IoT**: registran `device_code` único, `serial_number`, `firmware_version`, `connection_status` (`ONLINE`/`OFFLINE`/`INACTIVE`) y `last_seen_at`.
- **Asociación y Reemplazo (`POST /api/v1/vehicles/:id/device`)**: operación transaccional que cierra la asignación activa previa (`unassigned_at = NOW()` con `replacement_reason`) y crea la nueva asignación activa, preservando el historial consultable en `GET /api/v1/vehicles/:id/devices/history`.

### 3.3 Ingesta de Telemetría e Idempotencia
- Endpoint: `POST /api/v1/telemetry` (la lógica de negocio reside en `IngestTelemetryService`, totalmente desacoplada de HTTP para futuras integraciones MQTT).
- **Validaciones**: coordenadas válidas (`lat ∈ [-90, 90]`, `lon ∈ [-180, 180]`), `speed_kmh >= 0`, `0 <= fuel_level <= tank_capacity_liters`, `recorded_at` RFC3339 UTC válido.
- **Idempotencia**: controlada por `event_id` único (`ON CONFLICT (event_id) DO NOTHING`). Un evento repetido retorna `200 OK` con `duplicate: true` sin duplicar lecturas, alertas ni notificaciones WebSocket.
- **Separación de lectura/escritura**: el historial se guarda en `telemetry_events` y el último estado se actualiza en `vehicle_current_state` para lecturas O(1) en el Mapa en Vivo.

### 3.4 Predicción de Combustible y Alertas Predictivas
- Implementada mediante el patrón **Strategy**:
  - `RecentHistoryAutonomyStrategy`: calcula la tasa real de consumo a partir de lecturas recientes válidas (ignorando incrementos por repostaje) y realiza fallback a `BaseConsumptionAutonomyStrategy` (`autonomia_horas = combustible_actual_litros / consumo_promedio_litros_hora`).
- **Casos borde controlados**:
  - Tanque vacío (`0 L`) → autonomía `0h`, dispara alerta inmediata.
  - Consumo promedio `0` sin historial suficiente → estado `HasSufficientData = false` (sin división por cero ni alertas falsas).
- **Ciclo de vida de alertas**:
  - Si `autonomia_horas < 1.0` y no existe alerta `ACTIVE` → crea alerta `LOW_FUEL_AUTONOMY` (`CRITICAL`) y publica `alert_triggered` (solo a `ADMIN`).
  - Si ya existe alerta `ACTIVE` → no crea duplicados (reforzado además por índice único parcial en PostgreSQL).
  - Si tras una lectura/repostaje `autonomia_horas >= 1.0` → resuelve automáticamente la alerta activa y publica `alert_resolved`.
  - Un `ADMIN` también puede marcarla como atendida manualmente vía `PATCH /api/v1/alerts/:id/resolve`.

### 3.5 Analítica Histórica y Estado en Mapa
- `GET /api/v1/vehicles/:id/telemetry/history?range=1h|24h|7d` (o `from`/`to` UTC) entrega puntos de velocidad, combustible, porcentaje y temperatura junto con `critical_fuel_threshold_liters` (`1.0 * avg_consumption_lph`) para graficar la línea de umbral crítico.
- `health_status` calculado para marcadores del mapa:
  - `NORMAL` (verde): autonomía `>= 2h` y combustible `> 20%`.
  - `LOW_FUEL` (amarillo): autonomía `< 2h` o combustible `<= 20%`.
  - `CRITICAL_ALERT` (rojo): autonomía `< 1h` o alerta activa.
  - `NO_SIGNAL` (gris): sin señal / dispositivo offline.

### 3.6 WebSockets Multiplataforma y Notificaciones Dirigidas
- Endpoint `GET /api/v1/ws` compatible con navegadores (`?token=...&client_id=...&client_type=WEB`) y clientes PC/Móvil/IoT (`Authorization`, `X-Client-ID`, `X-Client-Type`).
- Los clientes pueden registrarse en `POST /api/v1/clients/register`, suscribirse dinámicamente por WS (`{"action":"subscribe","vehicle_ids":[...]}`) y recibir notificaciones dirigidas vía `POST /api/v1/notifications/send` filtrando por `client_ids`, `user_ids` o `client_types`.
- Incluye heartbeat (`Ping` cada 25s / timeout 60s), expulsión segura de clientes lentos y `server_time` UTC en todas las respuestas para soportar caché y reconexión offline en el frontend.
