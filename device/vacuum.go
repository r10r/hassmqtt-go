// File: device/vacuum.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// VacuumConfig represents the discovery payload for a vacuum.
type VacuumConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    CommandTopic        string              `json:"command_topic"`
    StateTopic          string              `json:"state_topic,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this vacuum.
func (v VacuumConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/vacuum/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
