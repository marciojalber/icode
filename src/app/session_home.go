package app

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/marciojalber/icode/src/ds"
	"github.com/marciojalber/icode/src/ui"
)

// sessionHome draws the home session
func (a *App) sessionHome() *fyne.Container {
	// It gets the options
	objects := make([]fyne.CanvasObject, 0, len(a.config.Operations)+2)
	objects = append(objects, widget.NewLabel("Select one action:"))
	reloadBtn := widget.NewButton("Reload config", func() {
		a.loadOperations()
		a.navigateTo(0)
	})
	reloadBtn.Importance = widget.HighImportance
	objects = append(objects, reloadBtn)
	for i, oper := range a.config.Operations {
		objects = append(objects, widget.NewButton(oper.Name, func() {
			a.navigateTo(i + 1)
		}))
	}

	// It gets the action logs
	actions := make([]fyne.CanvasObject, 0, len(a.logs)+1)
	actions = append(actions, canvas.NewText("", color.Black))
	for i := len(a.logs) - 1; i >= 0; i-- {
		actions = append(actions, container.NewHBox(
			canvas.NewText(a.logs[i].Action, color.Black),
			widget.NewButtonWithIcon("", theme.VisibilityIcon(), a.openActionLog(i)),
		))
	}

	// Button to clear action logs
	historyContainer := container.NewVBox(actions...)
	btnClear := widget.NewButtonWithIcon("Clear", theme.ContentClearIcon(), func() {
		a.logs = []ds.ActionLog{}
		a.navigateTo(0)
	})
	if len(a.logs) == 0 {
		btnClear.Disable()
	}

	// It mounts the page
	return container.NewHBox(
		container.NewVBox(
			objects...,
		),
		ui.FixedHSpace(2),
		container.NewVBox(
			container.NewGridWrap(
				fyne.NewSize(350, 350),
				container.NewScroll(
					ui.NewPanel(fmt.Sprintf("Actions History (%d)", len(a.logs)), historyContainer),
				),
			),
			container.NewHBox(
				btnClear,
				layout.NewSpacer(),
			),
		),
	)
}
