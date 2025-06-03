package device

// TagScannerConfig represents the discovery payload for a tag scanner.
type TagScannerConfig struct {
    BaseDevice
    Topic string `json:"topic"`
}

// Component returns the device type (constant for tag_scanner).
func (ts TagScannerConfig) Component() string {
    return "tag_scanner"
}
