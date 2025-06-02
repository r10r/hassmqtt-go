// File: device/notification.go
package device

import (
    "fmt"
    hassmqtt "example.com/hassmqtt"
)

// NotificationConfig represents the discovery payload for notifications.
type NotificationConfig struct {
    Name                 string              `json:"name"`
    UniqueID             string              `json:"unique_id"`
    MessageTopic         string              `json:"message_topic"`
    TitleTopic           string              `json:"title_topic,omitempty"`
    AvailabilityTopic    string              `json:"availability_topic,omitempty"`
    PayloadAvailable     string              `json:"payload_available,omitempty"`
    PayloadNotAvailable  string              `json:"payload_not_available,omitempty"`
    Device               hassmqtt.BaseDevice `json:"device"`
}

// Topic returns the MQTT discovery topic for this notification.
func (nt NotificationConfig) Topic(cfg *hassmqtt.Config) string {
    return fmt.Sprintf("%s/notify/%s/config", cfg.DiscoveryPrefix, cfg.DeviceID)
}
