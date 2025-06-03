package device

// AlarmControlPanelConfig represents the discovery payload for an alarm control panel.
type AlarmControlPanelConfig struct {
    BaseDevice
    StateTopic   string `json:"state_topic"`
    CommandTopic string `json:"command_topic"`
}

// Component returns the device type (constant for alarm_control_panel).
func (ac AlarmControlPanelConfig) Component() string {
    return "alarm_control_panel"
}
