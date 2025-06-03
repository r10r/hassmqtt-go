package hassmqtt

import (
    "encoding/json"
    "fmt"
    mqtt "github.com/eclipse/paho.mqtt.golang"
    "example.com/hassmqtt/device"
)

// Client holds the MQTT client, discovery prefix, and device identifier.
type Client struct {
    Client          mqtt.Client
    DiscoveryPrefix string // usually "homeassistant"
    DeviceID        string // unique ID for the device
}

// Device defines a device config that can provide its component type and discovery payload fields.
type Device interface {
    Component() string
}

// Publish publishes the device configuration to its discovery topic via MQTT.
// It logs the device type and topic path. The topic is constructed as:
// <DiscoveryPrefix>/<device_type>/<DeviceID>/config
func (c *Client) Publish(d Device) error {
    deviceType := d.Component()
    topic := fmt.Sprintf("%s/%s/%s/config", c.DiscoveryPrefix, deviceType, c.DeviceID)
    fmt.Printf("Publishing device type '%s' to topic '%s'
", deviceType, topic)
    payload, err := json.Marshal(d)
    if err != nil {
        return err
    }
    token := c.Client.Publish(topic, 0, true, payload)
    token.Wait()
    return token.Error()
}

// BaseDevice holds common device information for discovery payloads.
type BaseDevice struct {
    Identifiers  []string `json:"identifiers"`
    Manufacturer string   `json:"manufacturer,omitempty"`
    Model        string   `json:"model,omitempty"`
    Name         string   `json:"name,omitempty"`
}
