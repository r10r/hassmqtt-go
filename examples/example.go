package main

import (
    "fmt"
    mqtt "github.com/eclipse/paho.mqtt.golang"
    "example.com/hassmqtt"
    "example.com/hassmqtt/device"
)

func main() {
    // 1. Setup MQTT client options
    opts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1883").SetClientID("hassmqtt-example")
    client := mqtt.NewClient(opts)
    if token := client.Connect(); token.Wait() && token.Error() != nil {
        panic(token.Error())
    }

    // 2. Create Config for Home Assistant discovery
    cfg := &hassmqtt.Config{
        Client:          client,
        DiscoveryPrefix: "homeassistant",
        DeviceID:        "example_device_01",
    }

    // 3. Define a binary sensor
    bs := device.BinarySensorConfig{
        Name:         "Door Sensor",
        UniqueID:     "door_sensor_01",
        StateTopic:   "example/door/state",
        DeviceClass:  "door",
        PayloadOn:    "OPEN",
        PayloadOff:   "CLOSED",
        AvailabilityTopic:   "example/door/availability",
        PayloadAvailable:    "online",
        PayloadNotAvailable: "offline",
        Device: hassmqtt.BaseDevice{
            Identifiers:  []string{"example_device_01"},
            Manufacturer: "ExampleCorp",
            Model:        "DoorSensor v1",
            Name:         "Front Door Sensor",
        },
    }

    // 4. Publish to Home Assistant via MQTT
    if err := cfg.Register(bs); err != nil {
        fmt.Println("Error publishing binary sensor:", err)
    } else {
        fmt.Println("Binary sensor discovery published")
    }

    // 5. Define a light
    light := device.LightConfig{
        Name:               "Living Room Light",
        UniqueID:           "lr_light_01",
        CommandTopic:       "example/light/command",
        StateTopic:         "example/light/state",
        BrightnessCommandTopic: "example/light/brightness/set",
        BrightnessStateTopic:   "example/light/brightness/state",
        AvailabilityTopic:  "example/light/availability",
        PayloadAvailable:   "online",
        PayloadNotAvailable:  "offline",
        Device: hassmqtt.BaseDevice{
            Identifiers:  []string{"example_device_01"},
            Manufacturer: "ExampleCorp",
            Model:        "SmartLight v2",
            Name:         "Living Room Light",
        },
    }

    if err := cfg.Register(light); err != nil {
        fmt.Println("Error publishing light:", err)
    } else {
        fmt.Println("Light discovery published")
    }

    // Disconnect when done
    client.Disconnect(250)
}
