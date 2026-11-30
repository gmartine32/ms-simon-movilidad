CREATE TABLE IF NOT EXISTS alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    device_id UUID NOT NULL REFERENCES devices(id),
    alert_type VARCHAR(64) NOT NULL,
    severity VARCHAR(32) NOT NULL CHECK (severity IN ('WARNING', 'CRITICAL')),
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'RESOLVED')),
    message TEXT NOT NULL,
    autonomy_hours NUMERIC(10, 3) NOT NULL,
    fuel_level_liters NUMERIC(10, 3) NOT NULL,
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    resolved_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_active_alert_per_vehicle_type
    ON alerts(vehicle_id, alert_type)
    WHERE status = 'ACTIVE';

CREATE INDEX IF NOT EXISTS idx_alerts_status_triggered
    ON alerts(status, triggered_at DESC);
