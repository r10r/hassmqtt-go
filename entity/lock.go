// File: entity/lock.go
package entity

// LockConfig represents the discovery payload for a lock.
type LockConfig struct {
    Name                string     ` + "`json:\"name\"`" + `
    UniqueID            string     ` + "`json:\"unique_id\"`" + `
    CommandTopic        string     ` + "`json:\"command_topic\"`" + `
    StateTopic          string     ` + "`json:\"state_topic,omitempty\"`" + `
    CodeFormat          string     ` + "`json:\"code_format,omitempty\"`" + `
    AvailabilityTopic   string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable    string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable string     ` + "`json:\"payload_not_available,omitempty\"`" + `
    Device              BaseDevice ` + "`json:\"device\"`" + `
}
