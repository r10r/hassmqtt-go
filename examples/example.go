package main

import (
	"example.com/hassmqtt"
	"example.com/hassmqtt/device"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	// 1. Setup MQTT client options
	opts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1883").SetClientID("hassmqtt-example")
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	// 2. Create Client for Home Assistant discovery
	c := &hassmqtt.Client{
		Client:          client,
		DiscoveryPrefix: "homeassistant",
		DeviceID:        "example_device_01",
	}

	// 3. Define a binary sensor
	bs := device.BinarySensorConfig{
		Name:                "Door Sensor",
		UniqueID:            "door_sensor_01",
		StateTopic:          "example/door/state",
		DeviceClass:         "door",
		PayloadOn:           "OPEN",
		PayloadOff:          "CLOSED",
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
	fmt.Println(bs.Component())

	// 4. Publish to Home Assistant via MQTT
	if err := c.Publish(bs); err != nil {
		fmt.Println("Error publishing binary sensor:", err)
	}

	// 5. Define a light
	light := device.LightConfig{
		Name:                   "Living Room Light",
		UniqueID:               "lr_light_01",
		CommandTopic:           "example/light/command",
		StateTopic:             "example/light/state",
		BrightnessCommandTopic: "example/light/brightness/set",
		BrightnessStateTopic:   "example/light/brightness/state",
		AvailabilityTopic:      "example/light/availability",
		PayloadAvailable:       "online",
		PayloadNotAvailable:    "offline",
		Device: hassmqtt.BaseDevice{
			Identifiers:  []string{"example_device_01"},
			Manufacturer: "ExampleCorp",
			Model:        "SmartLight v2",
			Name:         "Living Room Light",
		},
	}
	fmt.Println(light.Component())

	if err := c.Publish(light); err != nil {
		fmt.Println("Error publishing light:", err)
	}

	// Disconnect when done
	client.Disconnect(250)
}
