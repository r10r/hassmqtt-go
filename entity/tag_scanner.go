// File: entity/tag_scanner.go
package entity

// TagScannerConfig represents the discovery payload for a tag scanner.
type TagScannerConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    Topic              string     ` + "`json:\"topic\"`" + `
    AvailabilityTopic  string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}
