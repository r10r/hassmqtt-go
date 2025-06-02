// File: device/select.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// SelectConfig represents the discovery payload for a select entity.
type SelectConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    StateTopic          string              `json:"state_topic"`
    CommandTopic        string              `json:"command_topic"`
    Options             []string            `json:"options,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this select.
func (s SelectConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/select/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
