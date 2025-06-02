// File: entity/alarm_control_panel.go
package entity

// BaseDevice holds common device information for discovery payloads.
type BaseDevice struct {
    Identifiers  []string ` + "`json:\"identifiers\"`" + `
    Manufacturer string   ` + "`json:\"manufacturer,omitempty\"`" + `
    Model        string   ` + "`json:\"model,omitempty\"`" + `
    Name         string   ` + "`json:\"name,omitempty\"`" + `
}

// AlarmControlPanelConfig represents the discovery payload for an alarm control panel.
type AlarmControlPanelConfig struct {
    Name               string     ` + "`json:\"name\"`" + `
    UniqueID           string     ` + "`json:\"unique_id\"`" + `
    StateTopic         string     ` + "`json:\"state_topic\"`" + `
    CommandTopic       string     ` + "`json:\"command_topic\"`" + `
    CodeFormat         string     ` + "`json:\"code_format,omitempty\"`" + `
    PendingTime        int        ` + "`json:\"pending_time,omitempty\"`" + `
    DelayTime          int        ` + "`json:\"delay_time,omitempty\"`" + `
    TriggerTime        int        ` + "`json:\"trigger_time,omitempty\"`" + ``
    AvailabilityTopic  string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable   string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable string    ` + "`json:\"payload_not_available,omitempty\"`" + `
    Device             BaseDevice ` + "`json:\"device\"`" + `
}
