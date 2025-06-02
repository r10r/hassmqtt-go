// File: device/binary_sensor.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// BinarySensorConfig represents the discovery payload for a binary sensor.
type BinarySensorConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    StateTopic          string              `json:"state_topic"`
    DeviceClass         string              `json:"device_class,omitempty"`
    PayloadOn           string              `json:"payload_on,omitempty"`
    PayloadOff          string              `json:"payload_off,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this binary sensor.
func (bs BinarySensorConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/binary_sensor/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
