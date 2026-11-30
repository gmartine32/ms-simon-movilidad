CREATE TABLE IF NOT EXISTS telemetry_events (
    id BIGSERIAL PRIMARY KEY,
    event_id VARCHAR(128) NOT NULL UNIQUE,
    device_id UUID NOT NULL REFERENCES devices(id),
    vehicle_id UUID NULL REFERENCES vehicles(id),
    latitude DOUBLE PRECISION NOT NULL CHECK (latitude >= -90 AND latitude <= 90),
    longitude DOUBLE PRECISION NOT NULL CHECK (longitude >= -180 AND longitude <= 180),
    speed_kmh NUMERIC(8, 2) NOT NULL DEFAULT 0 CHECK (speed_kmh >= 0),
    fuel_level_liters NUMERIC(10, 3) NOT NULL CHECK (fuel_level_liters >= 0),
    temperature_celsius NUMERIC(6, 2) NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL,
    ingested_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

CREATE INDEX IF NOT EXISTS idx_telemetry_vehicle_recorded
    ON telemetry_events(vehicle_id, recorded_at DESC);

CREATE INDEX IF NOT EXISTS idx_telemetry_device_recorded
    ON telemetry_events(device_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS vehicle_current_state (
    vehicle_id UUID PRIMARY KEY REFERENCES vehicles(id) ON DELETE CASCADE,
    device_id UUID NOT NULL REFERENCES devices(id),
    last_event_id VARCHAR(128) NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    speed_kmh NUMERIC(8, 2) NOT NULL DEFAULT 0,
    fuel_level_liters NUMERIC(10, 3) NOT NULL,
    fuel_percentage NUMERIC(6, 2) NOT NULL DEFAULT 0,
    temperature_celsius NUMERIC(6, 2) NOT NULL,
    estimated_autonomy_hours NUMERIC(10, 3) NULL,
    health_status VARCHAR(32) NOT NULL DEFAULT 'NORMAL'
        CHECK (health_status IN ('NORMAL', 'LOW_FUEL', 'CRITICAL_ALERT', 'NO_SIGNAL')),
    recorded_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);
