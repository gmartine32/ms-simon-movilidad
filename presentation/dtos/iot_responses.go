package dtos

import "time"

type APIResponse struct {
	Status     int       `json:"status"`
	Success    bool      `json:"success"`
	Message    string    `json:"message"`
	ServerTime time.Time `json:"server_time"`
	Data       any       `json:"data,omitempty"`
}

type UserDto struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

type AuthResponseDto struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserDto   `json:"user"`
}

type DeviceDto struct {
	ID               string     `json:"id"`
	DeviceCode       string     `json:"device_code"`
	SerialNumber     string     `json:"serial_number"`
	FirmwareVersion  string     `json:"firmware_version"`
	ConnectionStatus string     `json:"connection_status"`
	LastSeenAt       *time.Time `json:"last_seen_at,omitempty"`
}

type VehicleCurrentStateDto struct {
	DeviceCode             string    `json:"device_code"`
	LastEventID            string    `json:"last_event_id"`
	Latitude               float64   `json:"latitude"`
	Longitude              float64   `json:"longitude"`
	SpeedKmh               float64   `json:"speed_kmh"`
	FuelLevelLiters        float64   `json:"fuel_level_liters"`
	FuelPercentage         float64   `json:"fuel_percentage"`
	TemperatureCelsius     float64   `json:"temperature_celsius"`
	EstimatedAutonomyHours *float64  `json:"estimated_autonomy_hours,omitempty"`
	HealthStatus           string    `json:"health_status"`
	RecordedAt             time.Time `json:"recorded_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type VehicleDto struct {
	ID                 string                  `json:"id"`
	Plate              string                  `json:"plate"`
	Brand              string                  `json:"brand"`
	Model              string                  `json:"model"`
	Year               int                     `json:"year"`
	TankCapacityLiters float64                 `json:"tank_capacity_liters"`
	AvgConsumptionLPH  float64                 `json:"avg_consumption_lph"`
	Status             string                  `json:"status"`
	ActiveDevice       *DeviceDto              `json:"active_device,omitempty"`
	CurrentState       *VehicleCurrentStateDto `json:"current_state,omitempty"`
}

type VehicleDeviceAssignmentDto struct {
	ID                string     `json:"id"`
	VehicleID         string     `json:"vehicle_id"`
	DeviceID          string     `json:"device_id"`
	DeviceCode        string     `json:"device_code"`
	AssignedAt        time.Time  `json:"assigned_at"`
	UnassignedAt      *time.Time `json:"unassigned_at,omitempty"`
	ReplacementReason string     `json:"replacement_reason"`
}

type AlertDto struct {
	ID              string     `json:"id"`
	VehicleID       string     `json:"vehicle_id"`
	DeviceID        string     `json:"device_id"`
	DeviceCode      string     `json:"device_code"`
	AlertType       string     `json:"alert_type"`
	Severity        string     `json:"severity"`
	Status          string     `json:"status"`
	Message         string     `json:"message"`
	AutonomyHours   float64    `json:"autonomy_hours"`
	FuelLevelLiters float64    `json:"fuel_level_liters"`
	TriggeredAt     time.Time  `json:"triggered_at"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
}

type TelemetryHistoryPointDto struct {
	RecordedAt         time.Time `json:"recorded_at"`
	Latitude           float64   `json:"latitude"`
	Longitude          float64   `json:"longitude"`
	SpeedKmh           float64   `json:"speed_kmh"`
	FuelLevelLiters    float64   `json:"fuel_level_liters"`
	FuelPercentage     float64   `json:"fuel_percentage"`
	TemperatureCelsius float64   `json:"temperature_celsius"`
}

type TelemetryHistoryDto struct {
	VehicleID                   string                     `json:"vehicle_id"`
	DeviceCode                  string                     `json:"device_code"`
	TankCapacityLiters          float64                    `json:"tank_capacity_liters"`
	AvgConsumptionLPH           float64                    `json:"avg_consumption_lph"`
	CriticalFuelThresholdLiters float64                    `json:"critical_fuel_threshold_liters"`
	From                        time.Time                  `json:"from"`
	To                          time.Time                  `json:"to"`
	Points                      []TelemetryHistoryPointDto `json:"points"`
}

type ClientEndpointDto struct {
	ID              string     `json:"id"`
	ClientID        string     `json:"client_id"`
	UserID          string     `json:"user_id"`
	ClientType      string     `json:"client_type"`
	DeviceLabel     string     `json:"device_label"`
	IsActive        bool       `json:"is_active"`
	IsOnlineWS      bool       `json:"is_online_ws"`
	LastConnectedAt *time.Time `json:"last_connected_at,omitempty"`
}
