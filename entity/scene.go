// File: entity/scene.go
package entity

// SceneConfig represents the discovery payload for a scene.
type SceneConfig struct {
    Name         string     ` + "`json:\"name\"`" + `
    UniqueID     string     ` + "`json:\"unique_id\"`" + `
    CommandTopic string     ` + "`json:\"command_topic\"`" + `
    Device       BaseDevice ` + "`json:\"device\"`" + `
}
