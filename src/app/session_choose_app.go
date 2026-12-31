package app

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// sessionHome draws the home session
func (a *App) sessionChooseApp() *fyne.Container {
	objects := make([]fyne.CanvasObject, 0, len(a.config.Apps)+2)

	// Title
	objects = append(objects, widget.NewLabel("Select one app:"))

	// Reload button
	reloadBtn := widget.NewButtonWithIcon("Reload config", theme.ViewRefreshIcon(), func() {
		a.loadOperations()
		a.navigateTo(0)
	})
	reloadBtn.Importance = widget.HighImportance
	objects = append(objects, reloadBtn)

	// Apps
	for i := range a.config.Apps {
		objects = append(objects, widget.NewButton(a.config.Apps[i].Name, func() {
			a.AppChosen = uint8(i)
			a.navigateTo(1)
		}))
	}

	// It mounts the page
	return container.NewHBox(
		container.NewVBox(
			objects...,
		),
	)
}
