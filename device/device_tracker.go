// File: device/device_tracker.go
package device

import (
    "fmt"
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

// Topic returns the MQTT discovery topic for this device tracker.
func (dt DeviceTrackerConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/device_tracker/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
