package device

// CameraConfig represents the discovery payload for a camera.
type CameraConfig struct {
    BaseDevice
    URL       string `json:"url"`
    Framerate int    `json:"framerate,omitempty"`
}

// Component returns the device type (constant for camera).
func (cam CameraConfig) Component() string {
    return "camera"
}
