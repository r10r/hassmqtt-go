package device

// WaterHeaterConfig represents the discovery payload for a water heater.
type WaterHeaterConfig struct {
    BaseDevice
    CurrentTemperatureTopic string `json:"current_temperature_topic,omitempty"`
    TemperatureCommandTopic string `json:"temperature_command_topic,omitempty"`
    ModeStateTopic          string `json:"mode_state_topic,omitempty"`
    ModeCommandTopic        string `json:"mode_command_topic,omitempty"`
}

// Component returns the device type (constant for water_heater).
func (wh WaterHeaterConfig) Component() string {
    return "water_heater"
}
