package device

import (
	hassmqtt "example.com/hassmqtt"
)

// TagScannerConfig represents the discovery payload for a tag scanner.
type TagScannerConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	Topic               string              `json:"topic"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for tag_scanner).
func (ts TagScannerConfig) Component() string {
	return "tag_scanner"
}
