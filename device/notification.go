package device

// NotificationConfig represents the discovery payload for notifications.
type NotificationConfig struct {
    BaseDevice
    MessageTopic string `json:"message_topic"`
    TitleTopic   string `json:"title_topic,omitempty"`
}

// Component returns the device type (constant for notification).
func (nt NotificationConfig) Component() string {
    return "notify"
}
