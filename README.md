# HassMQTT Go Module

`hassmqtt` is a Go helper package for publishing device configurations to Home Assistant via MQTT Discovery. It provides a `Client` struct to manage the MQTT client and discovery namespace, and interfaces for various device types (e.g., sensors, switches, lights). Each device config implements a `Component` method to return the device type and relevant payload fields for discovery.

## Features

- Unified `Client.Publish(Device)` method to publish any device config
- Logs the device type and topic path during publish
- Shared fields (Name, UniqueID, AvailabilityTopic, PayloadAvailable, PayloadNotAvailable and Device info) moved to `device.BaseDevice`.
- Predefined device configs in the `device` package:
  - Alarm Control Panel
  - Binary Sensor
  - Button
  - Camera
  - Cover
  - Device Tracker
  - Device Trigger
  - Event
  - Fan
  - Humidifier
  - Image
  - Lawn Mower
  - Climate/HVAC
  - Light
  - Lock
  - Number
  - Select
  - Scene
  - Sensor
  - Siren
  - Switch
  - Text
  - Update
  - Vacuum
  - Valve
  - Water Heater
  - Notification
  - Tag Scanner

## Installation

```sh
go get example.com/hassmqtt
```

## Usage

1. Create an MQTT client (e.g., using Paho MQTT).
2. Construct a `hassmqtt.Client` with client, discovery prefix, and your unique device ID.
3. Instantiate a device config from the `device` package.
4. Call `client.Publish(myDeviceConfig)` to publish the discovery payload.

## Example
See `examples/example.go` for a complete demonstration.
