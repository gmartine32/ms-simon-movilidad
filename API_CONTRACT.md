# Contrato de API REST & WebSockets — `ms-simon-movilidad`

> Documento de integración para el **Frontend (Web, Móvil y PC/Desktop)**.  
> Base URL local por defecto: `http://localhost:8080/api/v1`  
> WebSocket URL local por defecto: `ws://localhost:8080/api/v1/ws`

---

## 1. Convenciones Generales

### Formato Estándar de Respuesta JSON (`APIResponse`)
Todas las respuestas REST siguen este sobre consistente (incluyendo `server_time` en UTC para sincronización y caché offline):

```json
{
  "status": 200,
  "success": true,
  "message": "vehicles retrieved",
  "server_time": "2026-11-27T20:15:00Z",
  "data": {}
}
```

### Autenticación y Headers
- Header requerido en rutas protegidas: `Authorization: Bearer <JWT>`
- Roles RBAC posibles en `user.role` y en el claim `role` del JWT:
  - `ADMIN`: acceso total, ve `device_code` sin enmascarar (`DEV-123456-XC54`), único rol con acceso al módulo de **Alertas** (REST y WebSocket).
  - `OPERATOR`: gestión operativa (vehículos, dispositivos, telemetría, notificaciones), ve `device_code` enmascarado (`DEV-****-XC54`), **sin acceso** a alertas (`403 Forbidden`).
  - `VIEWER`: solo lectura de flota/telemetría/historial, ve `device_code` enmascarado (`DEV-****-XC54`), **sin acceso** a alertas (`403 Forbidden`).

### Reglas de Privacidad (Backend-Enforced)
- El enmascaramiento de `device_code` lo aplica el backend automáticamente según el rol del token:
  - `ADMIN` → `DEV-123456-XC54`
  - `OPERATOR` / `VIEWER` → `DEV-****-XC54`

### Códigos HTTP de Error Comunes
- `400 Bad Request`: validación de body/params fallida (`ozzo-validation`) o input inválido.
- `401 Unauthorized`: token faltante, malformado, firma inválida o expirado → redirigir a `/login`.
- `403 Forbidden`: rol sin permisos (ej. `OPERATOR`/`VIEWER` intentando acceder a `/alerts`).
- `404 Not Found`: recurso no encontrado.
- `409 Conflict`: recurso duplicado (email, placa, `device_code`, alerta activa).
- `422 Unprocessable Entity`: dispositivo no asignado a ningún vehículo activo.

---

## 2. Endpoints de Autenticación

### 2.1 Login
- **Método y ruta**: `POST /api/v1/auth/login`
- **Roles**: Público
- **Body**:
```json
{
  "email": "admin@simonmovilidad.com",
  "password": "Password123!"
}
```
- **Validaciones**: `email` válido requerido; `password` requerido (6–128 chars).
- **Response `200 OK`**:
```json
{
  "status": 200,
  "success": true,
  "message": "authenticated",
  "server_time": "2026-11-27T20:15:00Z",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2026-11-28T20:15:00Z",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "admin@simonmovilidad.com",
      "full_name": "Admin Simon",
      "role": "ADMIN",
      "is_active": true
    }
  }
}
```
> **Claims del JWT**: `sub` (user ID), `email`, `role` (`ADMIN`|`OPERATOR`|`VIEWER`), `iss`, `iat`, `exp`.

---

### 2.2 Registrar Usuario
- **Método y ruta**: `POST /api/v1/auth/register`
- **Roles**: `ADMIN`
- **Body**:
```json
{
  "email": "operador@simonmovilidad.com",
  "full_name": "Carlos Operador",
  "password": "Password123!",
  "role": "OPERATOR"
}
```
- **Validaciones**: `email` válido; `full_name` (2–150 chars); `password` (8–128 chars); `role` en `["ADMIN", "OPERATOR", "VIEWER"]`.
- **Response `201 Created`**:
```json
{
  "status": 201,
  "success": true,
  "message": "user registered",
  "server_time": "2026-11-27T20:15:00Z",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "email": "operador@simonmovilidad.com",
    "full_name": "Carlos Operador",
    "role": "OPERATOR",
    "is_active": true
  }
}
```

---

## 3. Endpoints de Vehículos (Mapa en Vivo, Detalle e Historial)

### 3.1 Crear Vehículo
- **Método y ruta**: `POST /api/v1/vehicles`
- **Roles**: `ADMIN`, `OPERATOR`
- **Body**:
```json
{
  "plate": "ABC-123",
  "brand": "Chevrolet",
  "model": "NHR",
  "year": 2024,
  "tank_capacity_liters": 100.0,
  "avg_consumption_lph": 10.5
}
```
- **Validaciones**: `plate` (3–32 chars); `brand` (2–100); `model` (1–100); `year` (1950–2100); `tank_capacity_liters > 0`; `avg_consumption_lph >= 0`.
- **Response `201 Created`**: objeto `VehicleDto` (ver estructura en 3.2).

---

### 3.2 Listar Vehículos con Último Estado (Snapshot Mapa en Vivo + Re-Sync Offline)
- **Método y ruta**: `GET /api/v1/vehicles`
- **Roles**: `ADMIN`, `OPERATOR`, `VIEWER`
- **Uso en Frontend**: carga inicial del mapa, lista lateral y sincronización al recuperar conexión offline.
- **Response `200 OK`**:
```json
{
  "status": 200,
  "success": true,
  "message": "vehicles retrieved",
  "server_time": "2026-11-27T20:15:00Z",
  "data": [
    {
      "id": "a1b2c3d4-0000-0000-0000-000000000001",
      "plate": "ABC-123",
      "brand": "Chevrolet",
      "model": "NHR",
      "year": 2024,
      "tank_capacity_liters": 100,
      "avg_consumption_lph": 10.5,
      "status": "ACTIVE",
      "active_device": {
        "id": "d1e2f3a4-0000-0000-0000-000000000001",
        "device_code": "DEV-123456-XC54",
        "serial_number": "SN-998877",
        "firmware_version": "1.2.0",
        "connection_status": "ONLINE",
        "last_seen_at": "2026-11-27T20:14:55Z"
      },
      "current_state": {
        "device_code": "DEV-123456-XC54",
        "last_event_id": "evt-001",
        "latitude": 4.711,
        "longitude": -74.0721,
        "speed_kmh": 54.5,
        "fuel_level_liters": 25.0,
        "fuel_percentage": 25.0,
        "temperature_celsius": 78.4,
        "estimated_autonomy_hours": 2.38,
        "health_status": "NORMAL",
        "recorded_at": "2026-11-27T20:14:50Z",
        "updated_at": "2026-11-27T20:14:55Z"
      }
    }
  ]
}
```
> **Valores de `health_status`** (para color de marcadores en mapa):
> - `NORMAL` → Verde
> - `LOW_FUEL` → Amarillo (`< 2h` autonomía o `<= 20%` combustible)
> - `CRITICAL_ALERT` → Rojo (`< 1h` autonomía o alerta activa)
> - `NO_SIGNAL` → Gris (o `current_state == null` / `active_device.connection_status == "OFFLINE"`)

---

### 3.3 Obtener Detalle de Vehículo
- **Método y ruta**: `GET /api/v1/vehicles/:id`
- **Roles**: `ADMIN`, `OPERATOR`, `VIEWER`
- **Response `200 OK`**: `data` contiene un único `VehicleDto` (misma estructura de 3.2).

---

### 3.4 Analítica Histórica de Telemetría (Gráficos de Velocidad y Combustible)
- **Método y ruta**: `GET /api/v1/vehicles/:id/telemetry/history`
- **Roles**: `ADMIN`, `OPERATOR`, `VIEWER`
- **Query Params (opcionales)**:
  - `range`: `1h` | `24h` (default) | `7d`
  - `from`: timestamp RFC3339 UTC (ej. `2026-11-27T00:00:00Z`, sobreescribe `range`)
  - `to`: timestamp RFC3339 UTC (ej. `2026-11-27T23:59:59Z`)
  - `limit`: entero `1..5000` (default `1000`)
- **Response `200 OK`**:
```json
{
  "status": 200,
  "success": true,
  "message": "telemetry history retrieved",
  "server_time": "2026-11-27T20:15:00Z",
  "data": {
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "device_code": "DEV-****-XC54",
    "tank_capacity_liters": 100,
    "avg_consumption_lph": 10.5,
    "critical_fuel_threshold_liters": 10.5,
    "from": "2026-11-26T20:15:00Z",
    "to": "2026-11-27T20:15:00Z",
    "points": [
      {
        "recorded_at": "2026-11-27T19:00:00Z",
        "latitude": 4.71,
        "longitude": -74.07,
        "speed_kmh": 48.2,
        "fuel_level_liters": 35.0,
        "fuel_percentage": 35.0,
        "temperature_celsius": 76.5
      }
    ]
  }
}
```
> Usa `critical_fuel_threshold_liters` para dibujar la línea horizontal de umbral crítico (`< 1h` de autonomía) en el gráfico de combustible.

---

### 3.5 Asociar o Reemplazar Dispositivo IoT en Vehículo
- **Método y ruta**: `POST /api/v1/vehicles/:id/device`
- **Roles**: `ADMIN`, `OPERATOR`
- **Body**:
```json
{
  "device_id": "DEV-123456-XC54",
  "replacement_reason": "Reemplazo por daño en sensor de combustible"
}
```
> `device_id` acepta tanto el UUID del dispositivo como su `device_code`. Cierra automáticamente cualquier asignación previa manteniendo el historial.
- **Response `200 OK`**:
```json
{
  "status": 200,
  "success": true,
  "message": "device assigned to vehicle",
  "server_time": "2026-11-27T20:15:00Z",
  "data": {
    "id": "asg-001",
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "device_id": "d1e2f3a4-0000-0000-0000-000000000001",
    "device_code": "DEV-123456-XC54",
    "assigned_at": "2026-11-27T20:15:00Z",
    "replacement_reason": "Reemplazo por daño en sensor de combustible"
  }
}
```

---

### 3.6 Historial de Dispositivos del Vehículo
- **Método y ruta**: `GET /api/v1/vehicles/:id/devices/history`
- **Roles**: `ADMIN`, `OPERATOR`, `VIEWER`
- **Response `200 OK`**: `data` es un array de objetos `VehicleDeviceAssignmentDto` (con `unassigned_at` presente en dispositivos reemplazados).

---

## 4. Endpoints de Dispositivos IoT

### 4.1 Registrar Dispositivo IoT
- **Método y ruta**: `POST /api/v1/devices`
- **Roles**: `ADMIN`, `OPERATOR`
- **Body**:
```json
{
  "device_code": "DEV-123456-XC54",
  "serial_number": "SN-998877",
  "firmware_version": "1.2.0"
}
```
- **Response `201 Created`**: `data` contiene `DeviceDto`.

### 4.2 Listar Dispositivos y Estado de Conexión
- **Método y ruta**: `GET /api/v1/devices`
- **Roles**: `ADMIN`, `OPERATOR`, `VIEWER`
- **Response `200 OK`**: `data` es un array de `DeviceDto`.

---

## 5. Endpoint de Ingesta de Telemetría (y Botón Simulador Demo)

### 5.1 Ingestar Paquete de Telemetría
- **Método y ruta**: `POST /api/v1/telemetry`
- **Roles**: `ADMIN`, `OPERATOR`
- **Body**:
```json
{
  "device_id": "DEV-123456-XC54",
  "event_id": "evt-20261127-0001",
  "latitude": 4.711,
  "longitude": -74.0721,
  "speed_kmh": 54.5,
  "fuel_level": 4.2,
  "temperature": 81.0,
  "recorded_at": "2026-11-27T20:15:00Z"
}
```
- **Notas**:
  - `event_id` garantiza **idempotencia** (si se repite, responde `200 OK` con `"duplicate": true` sin duplicar alertas ni eventos WS).
  - `speed_kmh` es opcional (default `0`, debe ser `>= 0`).
  - `fuel_level` está en **litros** (`0 <= fuel_level <= tank_capacity_liters`).
  - Para el **botón Simulador Dev/Demo del frontend**: envía un `event_id` único (ej. `demo-${Date.now()}`) y un `fuel_level` menor a `avg_consumption_lph` para disparar una alerta predictiva en vivo por WebSocket.
- **Response `202 Accepted`** (o `200 OK` si es duplicado):
```json
{
  "status": 202,
  "success": true,
  "message": "telemetry ingested",
  "server_time": "2026-11-27T20:15:01Z",
  "data": {
    "event_id": "evt-20261127-0001",
    "duplicate": false,
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "device_code": "DEV-123456-XC54",
    "estimated_autonomy_hours": 0.4,
    "fuel_percentage": 4.2,
    "health_status": "CRITICAL_ALERT",
    "alert_triggered": true,
    "alert_resolved": false
  }
}
```

---

## 6. Endpoints de Alertas Predictivas (Solo `ADMIN`)

> Cualquier usuario con rol `OPERATOR` o `VIEWER` recibirá `403 Forbidden`.

### 6.1 Listar Alertas
- **Método y ruta**: `GET /api/v1/alerts`
- **Roles**: `ADMIN`
- **Query Params (opcionales)**:
  - `status`: `ACTIVE` | `RESOLVED` (si se omite, retorna todas ordenadas por `triggered_at DESC`)
- **Response `200 OK`**:
```json
{
  "status": 200,
  "success": true,
  "message": "alerts retrieved",
  "server_time": "2026-11-27T20:15:05Z",
  "data": [
    {
      "id": "alrt-001",
      "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
      "device_id": "d1e2f3a4-0000-0000-0000-000000000001",
      "device_code": "DEV-123456-XC54",
      "alert_type": "LOW_FUEL_AUTONOMY",
      "severity": "CRITICAL",
      "status": "ACTIVE",
      "message": "Low fuel autonomy predicted (0.40h remaining) for vehicle ABC-123",
      "autonomy_hours": 0.4,
      "fuel_level_liters": 4.2,
      "triggered_at": "2026-11-27T20:15:01Z",
      "resolved_at": null
    }
  ]
}
```

### 6.2 Marcar Alerta como Atendida / Resuelta
- **Método y ruta**: `PATCH /api/v1/alerts/:id/resolve`
- **Roles**: `ADMIN`
- **Body**: ninguno.
- **Response `200 OK`**: `data` contiene el `AlertDto` actualizado con `"status": "RESOLVED"` y `resolved_at`. También emite el evento WS `alert_resolved` a los clientes `ADMIN`.

---

## 7. Endpoints de Clientes Multiplataforma y Notificaciones Dirigidas

### 7.1 Registrar Identificador de Cliente (Web / Móvil / PC)
- **Método y ruta**: `POST /api/v1/clients/register`
- **Roles**: `ADMIN`, `OPERATOR`, `VIEWER`
- **Body**:
```json
{
  "client_id": "web-chrome-abc123",
  "client_type": "WEB",
  "device_label": "Dashboard Chrome Oficina",
  "vehicle_ids": ["a1b2c3d4-0000-0000-0000-000000000001"],
  "device_ids": []
}
```
- **Validaciones**: `client_id` (2–128 chars); `client_type` en `["WEB", "MOBILE", "DESKTOP", "IOT_DEVICE"]`.
- **Response `200 OK`**:
```json
{
  "status": 200,
  "success": true,
  "message": "client endpoint registered",
  "server_time": "2026-11-27T20:15:05Z",
  "data": {
    "id": "ep-001",
    "client_id": "web-chrome-abc123",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "client_type": "WEB",
    "device_label": "Dashboard Chrome Oficina",
    "is_active": true,
    "is_online_ws": true,
    "last_connected_at": "2026-11-27T20:15:00Z"
  }
}
```

### 7.2 Listar Clientes Registrados y Estado WS
- **Método y ruta**: `GET /api/v1/clients`
- **Roles**: `ADMIN`, `OPERATOR`
- **Response `200 OK`**: `data` es un array de `ClientEndpointDto` (incluye `is_online_ws: true|false`).

### 7.3 Enviar Notificación Dirigida por WebSocket
- **Método y ruta**: `POST /api/v1/notifications/send`
- **Roles**: `ADMIN`, `OPERATOR`
- **Body**:
```json
{
  "title": "Revisión requerida",
  "message": "Verificar unidad ABC-123 en ruta norte",
  "severity": "WARNING",
  "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
  "device_code": "DEV-123456-XC54",
  "target_client_ids": ["web-chrome-abc123", "mobile-android-01"],
  "target_user_ids": [],
  "target_client_types": ["WEB", "MOBILE"]
}
```
> Si `target_client_ids`, `target_user_ids` y `target_client_types` se envían vacíos, hace broadcast a todos los clientes conectados.
- **Response `202 Accepted`**: `{ status: 202, success: true, message: "notification dispatched", server_time: "..." }`.

---

## 8. Contrato WebSocket Multiplataforma (`GET /api/v1/ws`)

### 8.1 Conexión
- **Web (navegador)**:
  ```text
  ws://localhost:8080/api/v1/ws?token=<JWT>&client_id=<UUID_PERSISTIDO_EN_LOCALSTORAGE>&client_type=WEB
  ```
  *(Opcional: `&vehicle_ids=id1,id2` para suscribirse al conectar).*
- **Móvil / PC / Dispositivo**:
  - Puede usar query params o headers:
    - `Authorization: Bearer <JWT>`
    - `X-Client-ID: <id-unico-dispositivo>`
    - `X-Client-Type: MOBILE | DESKTOP | IOT_DEVICE`
- **Heartbeat**: el servidor envía frames `Ping` cada 25s y espera `Pong` en < 60s (los navegadores responden `Pong` automáticamente).
- **Reconexión offline**: usar backoff exponencial en frontend (ej. `1s, 2s, 4s, 8s, max 30s`) reutilizando el mismo `client_id` y luego llamar a `GET /api/v1/vehicles` (y `GET /api/v1/alerts?status=ACTIVE` si es `ADMIN`) para re-sincronizar caché local.

### 8.2 Mensajes que el Cliente Puede Enviar al Servidor (Suscripción Dinámica)
```json
{
  "action": "subscribe",
  "vehicle_ids": ["a1b2c3d4-0000-0000-0000-000000000001"],
  "device_ids": []
}
```
Para volver a recibir todos los vehículos:
```json
{
  "action": "unsubscribe"
}
```

### 8.3 Eventos que Envía el Servidor al Cliente

Todos los eventos siguen este formato:
```json
{
  "type": "telemetry_update | alert_triggered | alert_resolved | device_status | notification",
  "occurred_at": "2026-11-27T20:15:01Z",
  "server_time": "2026-11-27T20:15:01Z",
  "data": {}
}
```

#### a) `telemetry_update` (todos los roles; `device_code` enmascarado si no es `ADMIN`)
```json
{
  "type": "telemetry_update",
  "occurred_at": "2026-11-27T20:15:01Z",
  "server_time": "2026-11-27T20:15:01Z",
  "data": {
    "event_id": "evt-001",
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "device_id": "d1e2f3a4-0000-0000-0000-000000000001",
    "device_code": "DEV-****-XC54",
    "latitude": 4.711,
    "longitude": -74.0721,
    "speed_kmh": 54.5,
    "fuel_level_liters": 4.2,
    "fuel_percentage": 4.2,
    "temperature_celsius": 81.0,
    "estimated_autonomy_hours": 0.4,
    "health_status": "CRITICAL_ALERT",
    "recorded_at": "2026-11-27T20:15:00Z"
  }
}
```

#### b) `alert_triggered` / `alert_resolved` (**SOLO enviado a clientes `ADMIN`**)
```json
{
  "type": "alert_triggered",
  "occurred_at": "2026-11-27T20:15:01Z",
  "server_time": "2026-11-27T20:15:01Z",
  "data": {
    "alert_id": "alrt-001",
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "device_id": "d1e2f3a4-0000-0000-0000-000000000001",
    "device_code": "DEV-123456-XC54",
    "alert_type": "LOW_FUEL_AUTONOMY",
    "severity": "CRITICAL",
    "status": "ACTIVE",
    "message": "Low fuel autonomy predicted (0.40h remaining) for vehicle ABC-123",
    "autonomy_hours": 0.4,
    "fuel_level_liters": 4.2,
    "triggered_at": "2026-11-27T20:15:01Z",
    "resolved_at": null
  }
}
```

#### c) `device_status` (todos los roles)
```json
{
  "type": "device_status",
  "occurred_at": "2026-11-27T20:15:01Z",
  "server_time": "2026-11-27T20:15:01Z",
  "data": {
    "device_id": "d1e2f3a4-0000-0000-0000-000000000001",
    "device_code": "DEV-****-XC54",
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "connection_status": "ONLINE",
    "last_seen_at": "2026-11-27T20:15:01Z"
  }
}
```

#### d) `notification` (notificaciones dirigidas por `client_id`, `user_id` o `client_type`)
```json
{
  "type": "notification",
  "occurred_at": "2026-11-27T20:16:00Z",
  "server_time": "2026-11-27T20:16:00Z",
  "data": {
    "title": "Revisión requerida",
    "message": "Verificar unidad ABC-123 en ruta norte",
    "severity": "WARNING",
    "vehicle_id": "a1b2c3d4-0000-0000-0000-000000000001",
    "device_code": "DEV-****-XC54",
    "created_at": "2026-11-27T20:16:00Z"
  }
}
```
