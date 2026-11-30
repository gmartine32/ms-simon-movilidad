# Plan de Pruebas Controladas (`TEST_PLAN.md`) — Simon Movilidad

Protocolo controlado, repetible y matemáticamente exacto para validar todos los requisitos funcionales, de privacidad RBAC, tiempo real (WebSockets), paridad Web/Mobile y resiliencia offline del sistema **Simon Movilidad**.

---

## Notas Críticas sobre el Motor Predictivo

1. **En el primer paquete** de un vehículo/dispositivo, el backend calcula:
   $$\text{autonomía (h)} = \frac{\text{fuel\_level}}{\text{avg\_consumption\_lph}}$$
2. **A partir del segundo paquete**, el backend usa la **pendiente real de consumo reciente (`Δfuel / Δtiempo`)** para predecir cambios de carga o fugas.
3. **Regla para pruebas manuales**: evita enviar saltos bruscos hacia abajo en segundos sobre el mismo vehículo (ej. bajar de `60 L` a `15 L` en 5s equivale a quemar `~32,000 L/h` y llevará la autonomía predicha a `0 min`). Usa los **4 vehículos controlados** de este plan (uno por cada estado de salud) y usa **`Ruta en vivo`** para validar el desplazamiento continuo sobre calles reales.

---

## Automatización Rápida del Escenario Base (Seed Opcional)

Puedes crear los usuarios, dispositivos, vehículos y paquetes iniciales a mano desde la UI (Fase 1 y Fase 2) o poblar todo en 2 segundos ejecutando:

```bash
node scripts/seed-qa.mjs admin@simonmovilidad.com 'Admin123!'
```

*(El script es idempotente: si algún usuario, vehículo o dispositivo ya existe con `409 Conflict`, lo reutiliza sin fallar).*

---

## Fase 0 — Arranque del Entorno

1. **Ejecutar suites automatizadas**:
   - Web: `cd frontend-web && npm run typecheck && npm run lint && npm run test` *(9 suites, 26 tests PASS)*.
   - Mobile: `cd mobile-app && corepack pnpm run type-check && corepack pnpm test -- --watchman=false` *(9 suites, 48 tests PASS)*.
2. **Levantar clientes**:
   - Web: `cd frontend-web && npm run dev` → `http://localhost:5173`.
   - Mobile: `cd mobile-app && corepack pnpm ios` (o `corepack pnpm android`).
3. **Indicador inicial tras login**:
   - Pastilla superior en verde: **`En vivo`** (Web) y **`Conectado en vivo (WS)`** (Mobile).

---

## Fase 1 — Datos Maestros Controlados

### 1.1 Usuarios RBAC (`/users`, autenticado como `ADMIN`)

| Rol | Nombre completo | Email | Contraseña | Propósito |
| --- | --- | --- | --- | --- |
| `ADMIN` | Administrador Simon | `admin@simonmovilidad.com` | `Admin123!` | Códigos completos, alertas predictivas y registro de usuarios. |
| `OPERATOR` | Operador Simon | `operator@simonmovilidad.com` | `Operator123!` | Gestión flota/IoT y simulador; ve `DEV-****-XC54`; bloqueado en `/alerts`. |
| `VIEWER` | Observador Simon | `viewer@simonmovilidad.com` | `Viewer123!` | Solo lectura; ve `DEV-****-XC54`; sin acciones de escritura ni alertas. |

### 1.2 Dispositivos IoT (`/devices`)

| # | `device_code` | `serial_number` | `firmware_version` | Vista `ADMIN` | Vista `OPERATOR` / `VIEWER` | Uso |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `DEV-100101-XC54` | `SN-QA-101` | `1.2.0` | `DEV-100101-XC54` | `DEV-****-XC54` | Asociar a `SMN-101` |
| 2 | `DEV-200202-YB88` | `SN-QA-202` | `1.2.0` | `DEV-200202-YB88` | `DEV-****-YB88` | Asociar a `SMN-202` |
| 3 | `DEV-300303-ZR19` | `SN-QA-303` | `1.2.0` | `DEV-300303-ZR19` | `DEV-****-ZR19` | Asociar a `SMN-303` |
| 4 | `DEV-900999-RPL1` | `SN-QA-999` | `1.3.0` | `DEV-900999-RPL1` | `DEV-****-RPL1` | Reemplazo IoT en `SMN-202` |

### 1.3 Vehículos Controlados (`Mapa en vivo → + Nuevo`)

| Placa | Marca / Modelo / Año | Tanque (`L`) | Consumo (`L/h`) | Umbral `<1h` | Dispositivo asociado | Escenario |
| --- | --- | --- | --- | --- | --- | --- |
| **`SMN-101`** | Chevrolet · NHR Reward · `2025` | `100` | `10.0` | **`10.0 L`** | `DEV-100101-XC54` | **Verde (`NORMAL`)** + Ruta en vivo por calles |
| **`SMN-202`** | Hino · Dutro Pro · `2024` | `100` | `10.0` | **`10.0 L`** | `DEV-200202-YB88` | **Amarillo (`LOW_FUEL`)** + Reemplazo de hardware |
| **`SMN-303`** | Isuzu · Forward · `2025` | `60` | `12.0` | **`12.0 L`** | `DEV-300303-ZR19` | **Rojo (`CRITICAL_ALERT <1h`)** + Alerta WS/Push |
| **`SMN-404`** | Renault · Kangoo · `2023` | `50` | `5.0` | **`5.0 L`** | *(Sin dispositivo)* | **Gris (`NO_SIGNAL`)** |

---

## Fase 2 — Telemetría Inicial Controlada y Resultados Esperados

Enviar **1 paquete inicial** a cada unidad activa desde **`Simulador Demo`**:

| Vehículo | Latitud | Longitud | Ubicación Bogotá | Combustible (`L`) | Velocidad (`km/h`) | Temp. (`°C`) | Estado Esperado | Autonomía Esperada | `%` Tanque | Alcance Aprox. | ¿Alerta? |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **`SMN-101`** | `4.7024` | `-74.0543` | Autonorte / Cll 116 | **`65.0`** | **`50.0`** | **`78.5`** | `NORMAL` (Verde) | **`6h 30m`** (`6.50h`) | `65.0%` | **`~325.0 km`** | No |
| **`SMN-202`** | `4.6533` | `-74.0602` | Chapinero / Cra 7 | **`16.0`** | **`42.0`** | **`83.0`** | `LOW_FUEL` (Ámbar) | **`1h 36m`** (`1.60h`) | `16.0%` | **`~67.2 km`** | No |
| **`SMN-303`** | `4.6486` | `-74.1004` | Av. El Dorado | **`6.0`** | **`54.0`** | **`91.5`** | `CRITICAL_ALERT` (Rojo) | **`30 min`** (`0.50h`) | `10.0%` | **`~27.0 km`** | **SÍ (`CRITICAL`)** |

---

## Fase 3 — Protocolo de Casos de Prueba

### TC-01 · Ruta en Vivo por Calles Reales (`SMN-101`)
1. Seleccionar `SMN-101` en el mapa y hacer clic en **`Ruta en vivo`**.
2. **Esperado**: el marcador avanza cada `2.5s` sobre calles reales (OSRM), dibuja la polilínea azul de estela en Web y Mobile, mantiene velocidad estable (`47–51 km/h`), temperatura (`76.5–81.5 °C`), círculo de alcance proporcional y autonomía descendiendo suavemente sin rebotes hacia arriba.

### TC-02 · Bloqueo por Agotamiento (`0 min` / `0 km/h`)
1. Enviar paquete manual a `SMN-303` con `fuel_level: 0.1` e intentar iniciar **`Ruta en vivo`**.
2. **Esperado**: no arranca y notifica *"Unidad detenida — Se agotó la autonomía/combustible"*. Al pulsar **`Recargar 75%`**, recupera nivel `45.0 L` (`NORMAL`).

### TC-03 · Ciclo Completo de Alerta Predictiva (`ADMIN`)
1. Verificar toast accionable en `bottom-center` (Web) y notificación push con háptica (Mobile) al caer `SMN-303` bajo `< 1h`.
2. En `/alerts`, pulsar **`Resolver`** → pasa de `Activas` a `Resueltas` en tiempo real en ambos clientes vía `alert_resolved`.

### TC-04 · Reemplazo e Historial de Dispositivo (`SMN-202`)
1. En `SMN-202`, pulsar **`Reemplazar IoT`** → seleccionar `DEV-900999-RPL1` con motivo `"Mantenimiento preventivo de sensor"`.
2. **Esperado**: `DEV-900999-RPL1` figura **Activo** y `DEV-200202-YB88` figura **Reemplazado** en el historial del vehículo.

### TC-05 · Clientes Conectados y Notificaciones Dirigidas (`/clients`)
1. Verificar `Simon Web` y `Simon Mobile` con estado **`WS Online`**.
2. Enviar notificación dirigida (`WARNING`, broadcast o `MOBILE`, unidad `SMN-101`) → recepción instantánea en Web y Mobile.

### TC-06 · Privacidad de IDs y RBAC (`OPERATOR` y `VIEWER`)
1. Con `operator@simonmovilidad.com` (`Operator123!`): `Alertas` y `Usuarios` no aparecen en navegación; entrar a `/alerts` bloquea el acceso sin disparar `GET /api/v1/alerts`; códigos visibles como `DEV-****-XC54`.
2. Con `viewer@simonmovilidad.com` (`Viewer123!`): vista estrictamente de solo lectura con códigos enmascarados.

### TC-07 · Resiliencia Offline, Caché Local y Reconexión Backoff
1. Activar **Offline** en DevTools (o Modo Avión en Mobile) → aparece `OfflineBanner` con última hora sincronizada (`server_time`).
2. Recargar con `F5` en frío sin red → flota, mapa y gráficos consultados se hidratan desde **IndexedDB** (Web) / **MMKV** (Mobile).
3. Resolver una alerta o simular un paquete estando offline → contador sube a `1 acción en cola`.
4. Restaurar conexión → WebSocket reconecta con backoff exponencial (`1s..30s`), vacía la cola automáticamente y re-sincroniza `vehicles` y `alerts`.
