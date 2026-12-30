package ds

type OperationParam struct {
	Param    string `yaml:"param"`
	IsFlag   bool   `yaml:"isFlag"`
	Label    string `yaml:"label"`
	Required bool   `yaml:"required"`
}
