// File: device/tag_scanner.go
package device

import (
    "fmt"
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

// Topic returns the MQTT discovery topic for this tag scanner.
func (ts TagScannerConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/tag_scanner/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
