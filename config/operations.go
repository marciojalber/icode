package config

type Operation struct {
	Name   string
	Cmd    string
	Inputs []Arg
	Flags  []Arg
}

type Arg struct {
	Param    string
	Label    string
	Required bool
}

var (
	OperationsDir = "../edu/back"
	PreOperations = []string{}
	Operations    = []Operation{
		{
			Name: "Update static pages",
			Cmd:  "go run cmd/uigen/main.go updateStaticPages",
		},
		{
			Name: "Create new module",
			Cmd:  "go run cmd/uigen/main.go createModule",
			Inputs: []Arg{
				{
					Param:    "-path",
					Label:    "Name of the URL/folder",
					Required: true,
				},
				{
					Param:    "-name",
					Label:    "Module name",
					Required: true,
				},
				{
					Param:    "-layout",
					Label:    "Module layout",
					Required: true,
				},
			},
		},
		{
			Name: "Create new page",
			Cmd:  "go run cmd/uigen/main.go createPage",
			Inputs: []Arg{
				{
					Param:    "-path",
					Label:    "Name of the URL/file",
					Required: true,
				},
				{
					Param:    "-title",
					Label:    "Page title",
					Required: true,
				},
				{
					Param:    "-icon",
					Label:    "Page icon",
					Required: true,
				},
			},
		},
	}
)
