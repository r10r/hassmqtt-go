// File: device/switch.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// SwitchConfig represents the discovery payload for a switch.
type SwitchConfig struct {
    Name                 string              `json:"name"`
    UniqueID             string              `json:"unique_id"`
    CommandTopic         string              `json:"command_topic"`
    StateTopic           string              `json:"state_topic,omitempty"`
    AvailabilityTopic    string              `json:"availability_topic,omitempty"`
    PayloadOn            string              `json:"payload_on,omitempty"`
    PayloadOff           string              `json:"payload_off,omitempty"`
    PayloadAvailable     string              `json:"payload_available,omitempty"`
    PayloadNotAvailable  string              `json:"payload_not_available,omitempty"`
    Device               hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this switch.
func (sw SwitchConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/switch/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
