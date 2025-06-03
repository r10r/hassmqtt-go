package device

// ClimateConfig represents the discovery payload for a climate/HVAC entity.
type ClimateConfig struct {
    BaseDevice
    CurrentTemperatureTopic string `json:"current_temperature_topic,omitempty"`
    TemperatureCommandTopic string `json:"temperature_command_topic,omitempty"`
    ModeStateTopic          string `json:"mode_state_topic,omitempty"`
    ModeCommandTopic        string `json:"mode_command_topic,omitempty"`
    FanModeStateTopic       string `json:"fan_mode_state_topic,omitempty"`
    FanModeCommandTopic     string `json:"fan_mode_command_topic,omitempty"`
    SwingModeStateTopic     string `json:"swing_mode_state_topic,omitempty"`
    SwingModeCommandTopic   string `json:"swing_mode_command_topic,omitempty"`
}

// Component returns the device type (constant for climate).
func (c ClimateConfig) Component() string {
    return "climate"
}
