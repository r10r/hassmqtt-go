// File: entity/camera.go
package entity

// CameraConfig represents the discovery payload for a camera.
type CameraConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    Topic              string     ` + "`json:\"topic\"`" + `
    Framerate          int        ` + "`json:\"framerate,omitempty\"`" + `
    AvailabilityTopic  string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_available,omitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}
