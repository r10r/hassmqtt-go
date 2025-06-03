package device

// HumidifierConfig represents the discovery payload for a humidifier.
type HumidifierConfig struct {
    BaseDevice
    CommandTopic           string `json:"command_topic"`
    StateTopic             string `json:"state_topic,omitempty"`
    HumidityStateTopic     string `json:"humidity_state_topic,omitempty"`
    HumidityCommandTopic   string `json:"humidity_command_topic,omitempty"`
}

// Component returns the device type (constant for humidifier).
func (h HumidifierConfig) Component() string {
    return "humidifier"
}
