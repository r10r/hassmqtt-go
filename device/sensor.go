// File: device/sensor.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// SensorConfig represents the discovery payload for a sensor.
type SensorConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    StateTopic          string              `json:"state_topic"`
    UnitOfMeasurement   string              `json:"unit_of_measurement,omitempty"`
    DeviceClass         string              `json:"device_class,omitempty"`
    ValueTemplate       string              `json:"value_template,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this sensor.
func (s SensorConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/sensor/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
