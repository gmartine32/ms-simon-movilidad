CREATE TABLE IF NOT EXISTS client_endpoints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id VARCHAR(128) NOT NULL UNIQUE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_type VARCHAR(32) NOT NULL CHECK (client_type IN ('WEB', 'MOBILE', 'DESKTOP', 'IOT_DEVICE')),
    device_label VARCHAR(150) NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_connected_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);

CREATE INDEX IF NOT EXISTS idx_client_endpoints_user_id ON client_endpoints(user_id);
CREATE INDEX IF NOT EXISTS idx_client_endpoints_type ON client_endpoints(client_type);

CREATE TABLE IF NOT EXISTS client_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id VARCHAR(128) NOT NULL REFERENCES client_endpoints(client_id) ON DELETE CASCADE,
    vehicle_id UUID NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    device_id UUID NULL REFERENCES devices(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    CHECK (vehicle_id IS NOT NULL OR device_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_client_subscriptions_client ON client_subscriptions(client_id);
CREATE INDEX IF NOT EXISTS idx_client_subscriptions_vehicle ON client_subscriptions(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_client_subscriptions_device ON client_subscriptions(device_id);
