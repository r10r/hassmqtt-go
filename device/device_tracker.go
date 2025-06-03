package device

import (
	hassmqtt "example.com/hassmqtt"
)

// DeviceTrackerConfig represents the discovery payload for a device tracker.
type DeviceTrackerConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	StateTopic          string              `json:"state_topic"`
	PayloadHome         string              `json:"payload_home,omitempty"`
	PayloadNotHome      string              `json:"payload_not_home,omitempty"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for device_tracker).
func (dt DeviceTrackerConfig) Component() string {
	return "device_tracker"
}
