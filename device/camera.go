// File: device/camera.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// CameraConfig represents the discovery payload for a camera.
type CameraConfig struct {
    Name                string              `json:"name"`
    UniqueID            string              `json:"unique_id"`
    Topic               string              `json:"topic"`
    Framerate           int                 `json:"framerate,omitempty"`
    AvailabilityTopic   string              `json:"availability_topic,omitempty"`
    PayloadAvailable    string              `json:"payload_available,omitempty"`
    PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
    Device              hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this camera.
func (cam CameraConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/camera/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
