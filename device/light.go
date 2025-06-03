package device

// LightConfig represents the discovery payload for a light.
type LightConfig struct {
    BaseDevice
    CommandTopic           string `json:"command_topic"`
    StateTopic             string `json:"state_topic,omitempty"`
    BrightnessStateTopic   string `json:"brightness_state_topic,omitempty"`
    BrightnessCommandTopic string `json:"brightness_command_topic,omitempty"`
    ColorTempStateTopic    string `json:"color_temp_state_topic,omitempty"`
    ColorTempCommandTopic  string `json:"color_temp_command_topic,omitempty"`
    RGBStateTopic          string `json:"rgb_state_topic,omitempty"`
    RGBCommandTopic        string `json:"rgb_command_topic,omitempty"`
}

// Component returns the device type (constant for light).
func (l LightConfig) Component() string {
    return "light"
}
