package device

// NotificationConfig represents the discovery payload for notifications.
// Documentation: https://www.home-assistant.io/integrations/notify.mqtt#configuration
//
// BaseDevice fields documented in base_device.go
// MessageTopic: (Required) MQTT topic to send notification messages.
// TitleTopic: (Optional) MQTT topic to send notification title.
type NotificationConfig struct {
    BaseDevice
    // MessageTopic: Topic to send notification messages.
    MessageTopic string `json:"message_topic"`
    // TitleTopic: Topic to send notification title.
    TitleTopic   string `json:"title_topic,omitempty"`
}

// Component returns the device type (constant for notify).
func (nt NotificationConfig) Component() string {
    return "notify"
}
