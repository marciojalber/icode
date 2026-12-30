package ds

type Operation struct {
	Dir    string           `yaml:"dir"`
	Name   string           `yaml:"name"`
	Cmd    []string         `yaml:"cmd"`
	Params []OperationParam `yaml:"params"`
}
