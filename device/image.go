package device

// ImageConfig represents the discovery payload for an image.
type ImageConfig struct {
    BaseDevice
    UrlTopic           string `json:"url_topic"`
    AvailabilityTopic  string `json:"availability_topic,omitempty"`
}

// Component returns the device type (constant for image).
func (img ImageConfig) Component() string {
    return "image"
}
