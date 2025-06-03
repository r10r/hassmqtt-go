package device

import (
	hassmqtt "example.com/hassmqtt"
)

// CameraConfig represents the discovery payload for a camera.
type CameraConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	URL                 string              `json:"url"`
	Framerate           int                 `json:"framerate,omitempty"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for camera).
func (cam CameraConfig) Component() string {
	return "camera"
}
