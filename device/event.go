package device

// EventConfig represents a Home Assistant event publisher.
type EventConfig struct {
    BaseDevice
    EventTopic    string `json:"event_topic"`
    PayloadEvent  string `json:"payload_event,omitempty"`
}

// Component returns the device type (constant for event).
func (ec EventConfig) Component() string {
    return "event"
}
