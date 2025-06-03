package device

// LockConfig represents the discovery payload for a lock.
type LockConfig struct {
    BaseDevice
    CommandTopic      string `json:"command_topic"`
    StateTopic        string `json:"state_topic,omitempty"`
    CodeFormat        string `json:"code_format,omitempty"`
}

// Component returns the device type (constant for lock).
func (lk LockConfig) Component() string {
    return "lock"
}
