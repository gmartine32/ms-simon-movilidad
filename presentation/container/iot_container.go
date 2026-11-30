package container

import (
	"database/sql"
	alertsSvc "giandev/ms/application/service_application/alerts"
	authSvc "giandev/ms/application/service_application/auth"
	clientsSvc "giandev/ms/application/service_application/clients"
	devicesSvc "giandev/ms/application/service_application/devices"
	notificationsSvc "giandev/ms/application/service_application/notifications"
	telemetrySvc "giandev/ms/application/service_application/telemetry"
	vehiclesSvc "giandev/ms/application/service_application/vehicles"
	alertsUC "giandev/ms/application/use_case/alerts"
	authUC "giandev/ms/application/use_case/auth"
	clientsUC "giandev/ms/application/use_case/clients"
	devicesUC "giandev/ms/application/use_case/devices"
	eventsUC "giandev/ms/application/use_case/events"
	telemetryUC "giandev/ms/application/use_case/telemetry"
	vehiclesUC "giandev/ms/application/use_case/vehicles"
	servicePort "giandev/ms/domain/ports/application/service_application"
	infraPort "giandev/ms/domain/ports/infrastructure"
	domainServices "giandev/ms/domain/services"
	infraEvents "giandev/ms/infrastructure/events"
	alertsRepo "giandev/ms/infrastructure/repositories_impl/alerts"
	authRepo "giandev/ms/infrastructure/repositories_impl/auth"
	clientsRepo "giandev/ms/infrastructure/repositories_impl/clients"
	devicesRepo "giandev/ms/infrastructure/repositories_impl/devices"
	telemetryRepo "giandev/ms/infrastructure/repositories_impl/telemetry"
	vehiclesRepo "giandev/ms/infrastructure/repositories_impl/vehicles"
	"giandev/ms/infrastructure/security"
	ws "giandev/ms/presentation/websocket"
	"time"
)

type IoTContainer struct {
	TokenValidator                 infraPort.TokenValidator
	Hub                            *ws.Hub
	LoginService                   servicePort.LoginService
	RegisterUserService            servicePort.RegisterUserService
	CreateVehicleService           servicePort.CreateVehicleService
	ListVehiclesService            servicePort.ListVehiclesService
	GetVehicleService              servicePort.GetVehicleService
	CreateDeviceService            servicePort.CreateDeviceService
	ListDevicesService             servicePort.ListDevicesService
	AssignDeviceService            servicePort.AssignDeviceService
	GetVehicleDeviceHistoryService servicePort.GetVehicleDeviceHistoryService
	IngestTelemetryService         servicePort.IngestTelemetryService
	GetVehicleTelemetryHistorySvc  servicePort.GetVehicleTelemetryHistoryService
	ListAlertsService              servicePort.ListAlertsService
	ResolveAlertService            servicePort.ResolveAlertService
	RegisterClientEndpointService  servicePort.RegisterClientEndpointService
	ListClientEndpointsService     servicePort.ListClientEndpointsService
	SendTargetedNotificationSvc    servicePort.SendTargetedNotificationService
}

func NewIoTContainer(db *sql.DB, jwtSecret []byte, issuer string, tokenTTL time.Duration) *IoTContainer {
	eventBus := infraEvents.NewInMemoryEventBus()
	hub := ws.NewHub()
	eventBus.Subscribe(hub.DispatchEvent)

	hasher := &security.Argon2idHasherImpl{}
	verifier := &security.Argon2idVerifierImpl{}
	tokenGen := &security.JWTGeneratorHS256Impl{Secret: jwtSecret}
	tokenVal := &security.JWTValidatorHS256Impl{Secret: jwtSecret}

	// Repositories (SQL native via *sql.DB)
	findUserRepo := &authRepo.FindUserByEmailWithPostgresImpl{DB: db}
	createUserRepo := &authRepo.CreateUserWithPostgresImpl{DB: db}
	createVehicleRepo := &vehiclesRepo.CreateVehicleWithPostgresImpl{DB: db}
	listVehiclesRepo := &vehiclesRepo.ListVehiclesWithStatePostgresImpl{DB: db}
	getVehicleStateRepo := &vehiclesRepo.GetVehicleWithStatePostgresImpl{DB: db}
	getVehicleByIDRepo := &vehiclesRepo.GetVehicleByIDWithPostgresImpl{DB: db}
	createDeviceRepo := &devicesRepo.CreateDeviceWithPostgresImpl{DB: db}
	listDevicesRepo := &devicesRepo.ListDevicesWithPostgresImpl{DB: db}
	getDeviceByCodeRepo := &devicesRepo.GetDeviceByCodeWithPostgresImpl{DB: db}
	assignDeviceRepo := &devicesRepo.AssignDeviceToVehicleWithPostgresImpl{DB: db}
	deviceHistoryRepo := &devicesRepo.GetVehicleDeviceHistoryWithPostgresImpl{DB: db}
	activeAssignRepo := &devicesRepo.GetActiveAssignmentByDeviceWithPostgresImpl{DB: db}
	updateDevStatusRepo := &devicesRepo.UpdateDeviceStatusWithPostgresImpl{DB: db}
	insertTelemetryRepo := &telemetryRepo.InsertTelemetryIdempotentWithPostgresImpl{DB: db}
	recentTelemetryRepo := &telemetryRepo.GetRecentTelemetryWithPostgresImpl{DB: db}
	upsertStateRepo := &telemetryRepo.UpsertVehicleCurrentStateWithPostgresImpl{DB: db}
	telemetryHistRepo := &telemetryRepo.GetVehicleTelemetryHistoryWithPostgresImpl{DB: db}
	activeAlertRepo := &alertsRepo.GetActiveAlertByVehicleWithPostgresImpl{DB: db}
	createAlertRepo := &alertsRepo.CreateAlertWithPostgresImpl{DB: db}
	resolveAlertRepo := &alertsRepo.ResolveAlertWithPostgresImpl{DB: db}
	listAlertsRepo := &alertsRepo.ListAlertsWithPostgresImpl{DB: db}
	upsertClientRepo := &clientsRepo.UpsertClientEndpointWithPostgresImpl{DB: db}
	listClientsRepo := &clientsRepo.ListClientEndpointsWithPostgresImpl{DB: db}

	// Use Cases (strictly 1 repository per use case)
	findUserUC := &authUC.FindUserByEmailUseCaseImpl{Repo: findUserRepo}
	createUserUC := &authUC.CreateUserUseCaseImpl{Repo: createUserRepo}
	hashPasswordUC := &authUC.HashPasswordUseCaseImpl{Repo: hasher}
	verifyPasswordUC := &authUC.VerifyPasswordUseCaseImpl{Repo: verifier}
	generateTokenUC := &authUC.GenerateTokenUseCaseImpl{Repo: tokenGen}
	publishEventUC := &eventsUC.PublishEventUseCaseImpl{Repo: eventBus}
	createVehicleUC := &vehiclesUC.CreateVehicleUseCaseImpl{Repo: createVehicleRepo}
	listVehiclesUC := &vehiclesUC.ListVehiclesWithStateUseCaseImpl{Repo: listVehiclesRepo}
	getVehicleStateUC := &vehiclesUC.GetVehicleWithStateUseCaseImpl{Repo: getVehicleStateRepo}
	getVehicleByIDUC := &vehiclesUC.GetVehicleByIDUseCaseImpl{Repo: getVehicleByIDRepo}
	createDeviceUC := &devicesUC.CreateDeviceUseCaseImpl{Repo: createDeviceRepo}
	listDevicesUC := &devicesUC.ListDevicesUseCaseImpl{Repo: listDevicesRepo}
	getDeviceByCodeUC := &devicesUC.GetDeviceByCodeUseCaseImpl{Repo: getDeviceByCodeRepo}
	assignDeviceUC := &devicesUC.AssignDeviceToVehicleUseCaseImpl{Repo: assignDeviceRepo}
	deviceHistoryUC := &devicesUC.GetVehicleDeviceHistoryUseCaseImpl{Repo: deviceHistoryRepo}
	activeAssignUC := &devicesUC.GetActiveAssignmentByDeviceUseCaseImpl{Repo: activeAssignRepo}
	updateDevStatusUC := &devicesUC.UpdateDeviceStatusUseCaseImpl{Repo: updateDevStatusRepo}
	insertTelemetryUC := &telemetryUC.InsertTelemetryIdempotentUseCaseImpl{Repo: insertTelemetryRepo}
	recentTelemetryUC := &telemetryUC.GetRecentTelemetryUseCaseImpl{Repo: recentTelemetryRepo}
	upsertStateUC := &telemetryUC.UpsertVehicleCurrentStateUseCaseImpl{Repo: upsertStateRepo}
	telemetryHistUC := &telemetryUC.GetVehicleTelemetryHistoryUseCaseImpl{Repo: telemetryHistRepo}
	activeAlertUC := &alertsUC.GetActiveAlertByVehicleUseCaseImpl{Repo: activeAlertRepo}
	createAlertUC := &alertsUC.CreateAlertUseCaseImpl{Repo: createAlertRepo}
	resolveAlertUC := &alertsUC.ResolveAlertUseCaseImpl{Repo: resolveAlertRepo}
	listAlertsUC := &alertsUC.ListAlertsUseCaseImpl{Repo: listAlertsRepo}
	upsertClientUC := &clientsUC.UpsertClientEndpointUseCaseImpl{Repo: upsertClientRepo}
	listClientsUC := &clientsUC.ListClientEndpointsUseCaseImpl{Repo: listClientsRepo}

	autonomyStrategy := &domainServices.RecentHistoryAutonomyStrategy{
		Fallback: &domainServices.BaseConsumptionAutonomyStrategy{},
	}

	return &IoTContainer{
		TokenValidator: tokenVal,
		Hub:            hub,
		LoginService: &authSvc.LoginServiceImpl{
			FindUserByEmailUseCase: findUserUC,
			VerifyPasswordUseCase:  verifyPasswordUC,
			GenerateTokenUseCase:   generateTokenUC,
			TokenTTL:               tokenTTL,
			Issuer:                 issuer,
		},
		RegisterUserService: &authSvc.RegisterUserServiceImpl{
			HashPasswordUseCase: hashPasswordUC,
			CreateUserUseCase:   createUserUC,
		},
		CreateVehicleService: &vehiclesSvc.CreateVehicleServiceImpl{CreateVehicleUseCase: createVehicleUC},
		ListVehiclesService:  &vehiclesSvc.ListVehiclesServiceImpl{ListVehiclesWithStateUseCase: listVehiclesUC},
		GetVehicleService:    &vehiclesSvc.GetVehicleServiceImpl{GetVehicleWithStateUseCase: getVehicleStateUC},
		CreateDeviceService:  &devicesSvc.CreateDeviceServiceImpl{CreateDeviceUseCase: createDeviceUC},
		ListDevicesService:   &devicesSvc.ListDevicesServiceImpl{ListDevicesUseCase: listDevicesUC},
		AssignDeviceService: &devicesSvc.AssignDeviceServiceImpl{
			GetVehicleByIDUseCase:        getVehicleByIDUC,
			GetDeviceByCodeUseCase:       getDeviceByCodeUC,
			AssignDeviceToVehicleUseCase: assignDeviceUC,
		},
		GetVehicleDeviceHistoryService: &devicesSvc.GetVehicleDeviceHistoryServiceImpl{
			GetVehicleByIDUseCase:          getVehicleByIDUC,
			GetVehicleDeviceHistoryUseCase: deviceHistoryUC,
		},
		IngestTelemetryService: &telemetrySvc.IngestTelemetryServiceImpl{
			GetDeviceByCodeUseCase:           getDeviceByCodeUC,
			GetActiveAssignmentByDeviceUC:    activeAssignUC,
			GetVehicleByIDUseCase:            getVehicleByIDUC,
			InsertTelemetryIdempotentUseCase: insertTelemetryUC,
			GetRecentTelemetryUseCase:        recentTelemetryUC,
			UpsertVehicleCurrentStateUseCase: upsertStateUC,
			UpdateDeviceStatusUseCase:        updateDevStatusUC,
			GetActiveAlertByVehicleUseCase:   activeAlertUC,
			CreateAlertUseCase:               createAlertUC,
			ResolveAlertUseCase:              resolveAlertUC,
			PublishEventUseCase:              publishEventUC,
			FuelAutonomyStrategy:             autonomyStrategy,
		},
		GetVehicleTelemetryHistorySvc: &telemetrySvc.GetVehicleTelemetryHistoryServiceImpl{
			GetVehicleWithStateUseCase:        getVehicleStateUC,
			GetVehicleTelemetryHistoryUseCase: telemetryHistUC,
		},
		ListAlertsService: &alertsSvc.ListAlertsServiceImpl{ListAlertsUseCase: listAlertsUC},
		ResolveAlertService: &alertsSvc.ResolveAlertServiceImpl{
			ResolveAlertUseCase: resolveAlertUC,
			PublishEventUseCase: publishEventUC,
		},
		RegisterClientEndpointService: &clientsSvc.RegisterClientEndpointServiceImpl{UpsertClientEndpointUseCase: upsertClientUC},
		ListClientEndpointsService:    &clientsSvc.ListClientEndpointsServiceImpl{ListClientEndpointsUseCase: listClientsUC},
		SendTargetedNotificationSvc:   &notificationsSvc.SendTargetedNotificationServiceImpl{PublishEventUseCase: publishEventUC},
	}
}
