package device

// BaseDevice holds shared fields for discovery payloads.
type BaseDevice struct {
    Name                string   `json:"name"`
    UniqueID            string   `json:"unique_id"`
    AvailabilityTopic   string   `json:"availability_topic,omitempty"`
    PayloadAvailable    string   `json:"payload_available,omitempty"`
    PayloadNotAvailable string   `json:"payload_not_available,omitempty"`
    Identifiers         []string `json:"identifiers"`
    Manufacturer        string   `json:"manufacturer,omitempty"`
    Model               string   `json:"model,omitempty"`
}
