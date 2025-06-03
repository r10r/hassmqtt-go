package device

// FanConfig represents the discovery payload for a fan.
type FanConfig struct {
    BaseDevice
    CommandTopic            string `json:"command_topic"`
    SpeedStateTopic         string `json:"speed_state_topic,omitempty"`
    SpeedCommandTopic       string `json:"speed_command_topic,omitempty"`
    OscillationStateTopic   string `json:"oscillation_state_topic,omitempty"`
    OscillationCommandTopic string `json:"oscillation_command_topic,omitempty"`
}

// Component returns the device type (constant for fan).
func (f FanConfig) Component() string {
    return "fan"
}
