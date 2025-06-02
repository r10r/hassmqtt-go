// File: entity/light.go
package entity

// LightConfig represents the discovery payload for a light.
type LightConfig struct {
    Name                   string     ` + "`json:\"name\"`" + `
    UniqueID               string     ` + "`json:\"unique_id\"`" + `
    CommandTopic           string     ` + "`json:\"command_topic\"`" + `
    StateTopic             string     ` + "`json:\"state_topic,omitempty\"`" + `
    BrightnessStateTopic   string     ` + "`json:\"brightness_state_topic,omitempty\"`" + `
    BrightnessCommandTopic string     ` + "`json:\"brightness_command_topic,omitempty\"`" + `
    ColorTempStateTopic    string     ` + "`json:\"color_temp_state_topicomitempty\"`" + `
    ColorTempCommandTopic  string     ` + "`json:\"color_temp_command_topicomitempty\"`" + `
    RGBStateTopic          string     ` + "`json:\"rgb_state_topic,omitempty\"`" + `
    RGBCommandTopic        string     ` + "`json:\"rgb_command_topicomitempty\"`" + `
    AvailabilityTopic      string     ` + "`json:\"availability_topic,omitempty\"`" + `
    PayloadAvailable       string     ` + "`json:\"payload_available,omitempty\"`" + `
    PayloadNotAvailable    string     ` + "`json:\"payload_not_availableomitempty\"`" + `
    Device                 BaseDevice ` + "`json:\"device\"`" + `
}
