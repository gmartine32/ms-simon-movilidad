package websocket

import (
	"giandev/ms/domain/value_object"
	"net"
	"sync"
)

type Client struct {
	ClientID   string
	UserID     string
	Role       value_object.Role
	ClientType value_object.ClientType
	Conn       net.Conn
	Send       chan []byte

	subMu      sync.RWMutex
	vehicleIDs map[string]struct{}
	deviceIDs  map[string]struct{}

	closeOnce sync.Once
}

type Hub struct {
	mu          sync.RWMutex
	clientsByID map[string]*Client
	byUser      map[string]map[string]*Client
	byType      map[value_object.ClientType]map[string]*Client
}

func NewHub() *Hub {
	return &Hub{
		clientsByID: make(map[string]*Client),
		byUser:      make(map[string]map[string]*Client),
		byType:      make(map[value_object.ClientType]map[string]*Client),
	}
}
