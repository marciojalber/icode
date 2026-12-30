package config

import "github.com/marciojalber/icode/ds"

var (
	OperationsDir = "../edu/back"
	PreOperations = []string{}
	Operations    = []ds.Operation{
		{
			Name: "Update static pages",
			Cmd:  "go run cmd/uigen/main.go updateStaticPages",
		},
		{
			Name: "Create new module",
			Cmd:  "go run cmd/uigen/main.go createModule",
			Inputs: []ds.OperationArg{
				{
					Param:    "-path",
					Label:    "Name of the URL/folder",
					Required: true,
				},
				{
					Param:    "-verbose",
					IsFlag:   true,
					Label:    "Flag of test",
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
			Inputs: []ds.OperationArg{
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
