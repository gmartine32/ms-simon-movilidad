CREATE TABLE IF NOT EXISTS devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_code VARCHAR(64) NOT NULL UNIQUE,
    serial_number VARCHAR(100) NOT NULL UNIQUE,
    firmware_version VARCHAR(64) NOT NULL DEFAULT '1.0.0',
    connection_status VARCHAR(32) NOT NULL DEFAULT 'OFFLINE'
        CHECK (connection_status IN ('ONLINE', 'OFFLINE', 'INACTIVE')),
    last_seen_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

CREATE INDEX IF NOT EXISTS idx_devices_connection_status ON devices(connection_status);

CREATE TABLE IF NOT EXISTS vehicle_device_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    unassigned_at TIMESTAMPTZ NULL,
    replacement_reason TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_active_assignment_per_vehicle
    ON vehicle_device_assignments(vehicle_id)
    WHERE unassigned_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_active_assignment_per_device
    ON vehicle_device_assignments(device_id)
    WHERE unassigned_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_assignments_vehicle_history
    ON vehicle_device_assignments(vehicle_id, assigned_at DESC);
