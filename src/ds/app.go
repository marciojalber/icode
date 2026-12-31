package ds

type App struct {
	Name       string      `yaml:"name"`
	Dir        string      `yaml:"dir"`
	Operations []Operation `yaml:"operations"`
}
