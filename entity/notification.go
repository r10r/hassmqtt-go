// File: entity/notification.go
package entity

// NotificationConfig represents the discovery payload for notifications.
type NotificationConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    MessageTopic       string     ` + "`json:\"message_topic\"`" + `
    TitleTopic         string     ` + "`json:\"title_topicomitempty\"`" + `
    AvailabilityTopic  string     ` + "`json:\"availability_topicomitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_availableomitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}
