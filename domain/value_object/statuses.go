package value_object

type ConnectionStatus string

const (
	ConnectionStatusOnline   ConnectionStatus = "ONLINE"
	ConnectionStatusOffline  ConnectionStatus = "OFFLINE"
	ConnectionStatusInactive ConnectionStatus = "INACTIVE"
)

type HealthStatus string

const (
	HealthStatusNormal        HealthStatus = "NORMAL"
	HealthStatusLowFuel       HealthStatus = "LOW_FUEL"
	HealthStatusCriticalAlert HealthStatus = "CRITICAL_ALERT"
	HealthStatusNoSignal      HealthStatus = "NO_SIGNAL"
)

type AlertStatus string

const (
	AlertStatusActive   AlertStatus = "ACTIVE"
	AlertStatusResolved AlertStatus = "RESOLVED"
)

type AlertType string

const (
	AlertTypeLowFuelAutonomy AlertType = "LOW_FUEL_AUTONOMY"
)

type AlertSeverity string

const (
	AlertSeverityWarning  AlertSeverity = "WARNING"
	AlertSeverityCritical AlertSeverity = "CRITICAL"
)
