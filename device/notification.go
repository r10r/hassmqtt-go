package device

import (
	hassmqtt "example.com/hassmqtt"
)

// NotificationConfig represents the discovery payload for notifications.
type NotificationConfig struct {
	Name                string              `json:"name"`
	UniqueID            string              `json:"unique_id"`
	MessageTopic        string              `json:"message_topic"`
	TitleTopic          string              `json:"title_topic,omitempty"`
	AvailabilityTopic   string              `json:"availability_topic,omitempty"`
	PayloadAvailable    string              `json:"payload_available,omitempty"`
	PayloadNotAvailable string              `json:"payload_not_available,omitempty"`
	Device              hassmqtt.BaseDevice `json:"device"`
}

// Component returns the device type (constant for notification).
func (nt NotificationConfig) Component() string {
	return "notify"
}
