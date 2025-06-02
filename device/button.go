// File: device/button.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// ButtonConfig represents the discovery payload for a button.
type ButtonConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    CommandTopic        string              `json:"command_topic"`
    PayloadPress        string              `json:"payload_press,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this button.
func (btn ButtonConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/button/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
