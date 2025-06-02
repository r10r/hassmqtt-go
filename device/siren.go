// File: device/siren.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// SirenConfig represents the discovery payload for a siren.
type SirenConfig struct {
    Name                 string              `json:"name"`
    UniqueID             string              `json:"unique_id"`
    CommandTopic         string              `json:"command_topic"`
    StateTopic           string              `json:"state_topic,omitempty"`
    DurationStateTopic   string              `json:"duration_state_topic,omitempty"`
    DurationCommandTopic string              `json:"duration_command_topic,omitempty"`
    AvailabilityTopic    string              `json:"availability_topic,omitempty"`
    PayloadAvailable     string              `json:"payload_available,omitempty"`
    PayloadNotAvailable  string              `json:"payload_not_available,omitempty"`
    Device               hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this siren.
func (sr SirenConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/siren/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
