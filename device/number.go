// File: device/number.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// NumberConfig represents the discovery payload for a number entity.
type NumberConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    StateTopic          string              `json:"state_topic"`
    CommandTopic        string              `json:"command_topic"`
    Min                 float64             `json:"min,omitempty"`
    Max                 float64             `json:"max,omitempty"`
    Step                float64             `json:"step,omitempty"`
    UnitOfMeasurement   string              `json:"unit_of_measurement,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this number.
func (n NumberConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/number/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
