#!/usr/bin/env node

/**
 * Script idempotente para poblar el escenario controlado de QA definido en TEST_PLAN.md.
 *
 * Uso:
 *   node scripts/seed-qa.mjs <admin_email> <admin_password> [api_base_url]
 *
 * Ejemplo:
 *   node scripts/seed-qa.mjs admin@simonmovilidad.com MiClaveSegura
 */

const [, , argEmail, argPassword, customBaseUrl] = process.argv;

const adminEmail = argEmail || 'admin@simonmovilidad.com';
const adminPassword = argPassword || 'Admin123!';

const BASE_URL = (customBaseUrl || 'https://ws.finanzauto.gianmartinez.space/api/v1').replace(
  /\/+$/,
  '',
);

async function apiRequest(path, { method = 'GET', token, body } = {}) {
  const headers = { Accept: 'application/json' };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(`${BASE_URL}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  const json = await res.json().catch(() => null);
  return { status: res.status, ok: res.ok, json };
}

async function main() {
  console.log(`\nConectando a ${BASE_URL}...`);
  const loginRes = await apiRequest('/auth/login', {
    method: 'POST',
    body: { email: adminEmail, password: adminPassword },
  });

  if (!loginRes.ok || !loginRes.json?.data?.token) {
    console.error('Error al autenticar ADMIN:', loginRes.json?.message || loginRes.status);
    process.exit(1);
  }

  const token = loginRes.json.data.token;
  console.log(`Autenticado como ${loginRes.json.data.user.full_name} (${loginRes.json.data.user.role})\n`);

  // 1. Usuarios RBAC de QA
  const qaUsers = [
    {
      email: 'operator@simonmovilidad.com',
      full_name: 'Operador Simon',
      password: 'Operator123!',
      role: 'OPERATOR',
    },
    {
      email: 'viewer@simonmovilidad.com',
      full_name: 'Observador Simon',
      password: 'Viewer123!',
      role: 'VIEWER',
    },
  ];

  for (const u of qaUsers) {
    const res = await apiRequest('/auth/register', { method: 'POST', token, body: u });
    if (res.ok) {
      console.log(`[USER] Creado ${u.email} (${u.role})`);
    } else if (res.status === 409) {
      console.log(`[USER] Ya existe ${u.email} (${u.role})`);
    } else {
      console.warn(`[USER] Aviso en ${u.email}: ${res.json?.message || res.status}`);
    }
  }

  // 2. Dispositivos IoT
  const qaDevices = [
    { device_code: 'DEV-100101-XC54', serial_number: 'SN-QA-101', firmware_version: '1.2.0' },
    { device_code: 'DEV-200202-YB88', serial_number: 'SN-QA-202', firmware_version: '1.2.0' },
    { device_code: 'DEV-300303-ZR19', serial_number: 'SN-QA-303', firmware_version: '1.2.0' },
    { device_code: 'DEV-900999-RPL1', serial_number: 'SN-QA-999', firmware_version: '1.3.0' },
  ];

  for (const d of qaDevices) {
    const res = await apiRequest('/devices', { method: 'POST', token, body: d });
    if (res.ok) {
      console.log(`[DEVICE] Creado ${d.device_code}`);
    } else if (res.status === 409) {
      console.log(`[DEVICE] Ya existe ${d.device_code}`);
    } else {
      console.warn(`[DEVICE] Aviso en ${d.device_code}: ${res.json?.message || res.status}`);
    }
  }

  const allDevicesRes = await apiRequest('/devices', { token });
  const devicesByCode = new Map(
    (allDevicesRes.json?.data || []).map((d) => [d.device_code, d]),
  );

  // 3. Vehículos controlados
  const qaVehicles = [
    {
      plate: 'SMN-101',
      brand: 'Chevrolet',
      model: 'NHR Reward',
      year: 2025,
      tank_capacity_liters: 100,
      avg_consumption_lph: 10.0,
      deviceCode: 'DEV-100101-XC54',
      initialTelemetry: {
        latitude: 4.7024,
        longitude: -74.0543,
        fuel_level: 65.0,
        speed_kmh: 50.0,
        temperature: 78.5,
      },
    },
    {
      plate: 'SMN-202',
      brand: 'Hino',
      model: 'Dutro Pro',
      year: 2024,
      tank_capacity_liters: 100,
      avg_consumption_lph: 10.0,
      deviceCode: 'DEV-200202-YB88',
      initialTelemetry: {
        latitude: 4.6533,
        longitude: -74.0602,
        fuel_level: 16.0,
        speed_kmh: 42.0,
        temperature: 83.0,
      },
    },
    {
      plate: 'SMN-303',
      brand: 'Isuzu',
      model: 'Forward',
      year: 2025,
      tank_capacity_liters: 60,
      avg_consumption_lph: 12.0,
      deviceCode: 'DEV-300303-ZR19',
      initialTelemetry: {
        latitude: 4.6486,
        longitude: -74.1004,
        fuel_level: 6.0,
        speed_kmh: 54.0,
        temperature: 91.5,
      },
    },
    {
      plate: 'SMN-404',
      brand: 'Renault',
      model: 'Kangoo',
      year: 2023,
      tank_capacity_liters: 50,
      avg_consumption_lph: 5.0,
      deviceCode: null,
      initialTelemetry: null,
    },
  ];

  for (const v of qaVehicles) {
    const createRes = await apiRequest('/vehicles', {
      method: 'POST',
      token,
      body: {
        plate: v.plate,
        brand: v.brand,
        model: v.model,
        year: v.year,
        tank_capacity_liters: v.tank_capacity_liters,
        avg_consumption_lph: v.avg_consumption_lph,
      },
    });
    if (createRes.ok) {
      console.log(`[VEHICLE] Creado ${v.plate}`);
    } else if (createRes.status === 409) {
      console.log(`[VEHICLE] Ya existe ${v.plate}`);
    } else {
      console.warn(`[VEHICLE] Aviso en ${v.plate}: ${createRes.json?.message || createRes.status}`);
    }
  }

  const allVehiclesRes = await apiRequest('/vehicles', { token });
  const vehiclesByPlate = new Map(
    (allVehiclesRes.json?.data || []).map((v) => [v.plate, v]),
  );

  // 4. Asociaciones de dispositivos + telemetría inicial controlada
  console.log('\nAsociando dispositivos y enviando telemetría inicial controlada...');
  const summaryRows = [];

  for (const spec of qaVehicles) {
    const vehicle = vehiclesByPlate.get(spec.plate);
    if (!vehicle) continue;

    if (spec.deviceCode) {
      const dev = devicesByCode.get(spec.deviceCode);
      if (dev && vehicle.active_device?.device_code !== spec.deviceCode) {
        await apiRequest(`/vehicles/${vehicle.id}/device`, {
          method: 'POST',
          token,
          body: {
            device_id: dev.id,
            replacement_reason: 'Asignación inicial escenario QA controlado',
          },
        });
      }

      if (dev && spec.initialTelemetry) {
        const steps = 6;
        const stepMinutes = 5;
        const stepHours = stepMinutes / 60;
        const nowMs = Date.now();
        let lastData = null;

        for (let i = steps - 1; i >= 0; i -= 1) {
          const timestamp = new Date(nowMs - i * stepMinutes * 60_000).toISOString();
          const fuelAtStep = Math.min(
            spec.tank_capacity_liters,
            Number((spec.initialTelemetry.fuel_level + i * spec.avg_consumption_lph * stepHours).toFixed(2)),
          );
          const latOffset = -i * 0.0018;
          const lngOffset = -i * 0.0012;
          const speedVariation = i % 2 === 0 ? 0 : -3.5;
          const tempVariation = i % 2 === 0 ? 0 : -1.2;

          const telRes = await apiRequest('/telemetry', {
            method: 'POST',
            token,
            body: {
              device_id: dev.id,
              event_id: `seed-qa-${spec.plate}-step-${steps - i}-${nowMs}`,
              latitude: Number((spec.initialTelemetry.latitude + latOffset).toFixed(6)),
              longitude: Number((spec.initialTelemetry.longitude + lngOffset).toFixed(6)),
              fuel_level: fuelAtStep,
              speed_kmh: Math.max(0, Number((spec.initialTelemetry.speed_kmh + speedVariation).toFixed(1))),
              temperature: Number((spec.initialTelemetry.temperature + tempVariation).toFixed(1)),
              recorded_at: timestamp,
            },
          });
          lastData = telRes.json?.data;
        }

        const d = lastData;
        summaryRows.push({
          Placa: spec.plate,
          Dispositivo: spec.deviceCode,
          Estado: d?.health_status || 'ERROR',
          'Autonomía (h)': d?.estimated_autonomy_hours ?? '—',
          'Combustible (%)': d?.fuel_percentage ?? '—',
          'Alerta Disparada': d?.alert_triggered ? 'SÍ' : 'No',
        });
      }
    } else {
      summaryRows.push({
        Placa: spec.plate,
        Dispositivo: '(Sin dispositivo)',
        Estado: 'NO_SIGNAL',
        'Autonomía (h)': '—',
        'Combustible (%)': '—',
        'Alerta Disparada': 'No',
      });
    }
  }

  console.log('\nEscenario controlado listo:');
  console.table(summaryRows);
}

main().catch((err) => {
  console.error('Error inesperado en seed-qa:', err);
  process.exit(1);
});
