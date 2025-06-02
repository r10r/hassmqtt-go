// File: hassmqtt.go
package hassmqtt

import (
    "encoding/json"
    mqtt "github.com/eclipse/paho.mqtt.golang"
    "example.com/hassmqtt/device"
)

// Config holds the MQTT client, discovery prefix, and device identifier.
type Config struct {
    Client          mqtt.Client
    DiscoveryPrefix string // usually "homeassistant"
    DeviceID        string // unique ID for the device
}

// Publisher defines a device config that can provide its discovery topic.
type Publisher interface {
    Topic(cfg *Config) string
}

// Register publishes the device configuration to its discovery topic via MQTT.
func (cfg *Config) Register(p Publisher) error {
    topic := p.Topic(cfg)
    payload, err := json.Marshal(p)
    if err != nil {
        return err
    }
    token := cfg.Client.Publish(topic, 0, true, payload)
    token.Wait()
    return token.Error()
}

// BaseDevice holds common device information for discovery payloads.
type BaseDevice struct {
    Identifiers  []string ` + "`json:"identifiers"`" + `
    Manufacturer string   ` + "`json:"manufacturer,omitempty"`" + `
    Model        string   ` + "`json:"model,omitempty"`" + `
    Name         string   ` + "`json:"name,omitempty"`" + `
}
