package app

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"github.com/marciojalber/icode/src/ds"
	"go.yaml.in/yaml/v3"
)

// App is the struct to manage the App state
type App struct {
	pageIdx   uint8
	AppChosen uint8
	window    fyne.Window
	autofocus fyne.Focusable
	content   *fyne.Container
	logs      [][]ds.ActionLog
	config    ds.Config
}

// navigateTo changes the current page
func Run() {
	fyneApp := app.New()
	window := fyneApp.NewWindow("My Application")
	// fyneApp.Settings().SetTheme(theme.DarkTheme())

	icodeApp := &App{
		window: window,
	}
	icodeApp.content = container.NewStack()

	icodeApp.loadOperations()
	icodeApp.navigateTo(0)
	window.SetContent(icodeApp.content)
	window.Resize(fyne.NewSize(800, 500))
	window.ShowAndRun()
}

// navigateTo changes the current page
func (a *App) loadOperations() {
	configFile := "./config/apps.yaml"
	if _, err := os.Stat(configFile); err != nil {
		fmt.Println("File not found: " + configFile)
		return
	}

	configContent, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Println("Error trying to read " + configFile + ": " + err.Error())
		return
	}

	err = yaml.Unmarshal(configContent, &a.config)
	if err != nil {
		fmt.Println("Error trying to parse " + configFile + ": " + err.Error())
		return
	}

	a.logs = make([][]ds.ActionLog, len(a.config.Apps))
}

// navigateTo changes the current page
func (a *App) navigateTo(pageIdx uint8) {
	a.pageIdx = pageIdx
	a.autofocus = nil

	var objects *fyne.Container

	switch a.pageIdx {
	case 0:
		objects = a.sessionChooseApp()

	case 1:
		objects = a.sessionChooseOperation()

	case 2, 3, 4, 5, 6, 7, 8, 9:

	default:
		objects = a.sessionRunOperation()
	}

	a.content.Objects = []fyne.CanvasObject{
		container.NewCenter(objects),
	}

	// a.content.Refresh()

	a.window.Canvas().Focus(a.autofocus)
}
