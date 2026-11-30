package websocket

import "giandev/ms/domain/events"

// MatchesTarget determines whether a WebSocket client should receive an event
// based on targeted client_ids, user_ids, client_types, and vehicle/device subscriptions.
func MatchesTarget(client *Client, target events.EventTarget) bool {
	if len(target.ClientIDs) > 0 {
		matched := false
		for _, id := range target.ClientIDs {
			if id == client.ClientID {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	if len(target.UserIDs) > 0 {
		matched := false
		for _, id := range target.UserIDs {
			if id == client.UserID {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	if len(target.ClientTypes) > 0 {
		matched := false
		for _, ct := range target.ClientTypes {
			if ct == client.ClientType {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	client.subMu.RLock()
	hasVehicleSubs := len(client.vehicleIDs) > 0
	hasDeviceSubs := len(client.deviceIDs) > 0
	_, vehicleOK := client.vehicleIDs[target.VehicleID]
	_, deviceOK := client.deviceIDs[target.DeviceID]
	client.subMu.RUnlock()

	if (hasVehicleSubs || hasDeviceSubs) && len(target.ClientIDs) == 0 && len(target.UserIDs) == 0 {
		if target.VehicleID != "" && hasVehicleSubs && vehicleOK {
			return true
		}
		if target.DeviceID != "" && hasDeviceSubs && deviceOK {
			return true
		}
		if target.VehicleID != "" || target.DeviceID != "" {
			return false
		}
	}

	return true
}
