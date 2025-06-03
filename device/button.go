package device

// ButtonConfig represents the discovery payload for a button.
type ButtonConfig struct {
    BaseDevice
    CommandTopic string `json:"command_topic"`
    PayloadPress string `json:"payload_press,omitempty"`
}

// Component returns the device type (constant for button).
func (btn ButtonConfig) Component() string {
    return "button"
}
