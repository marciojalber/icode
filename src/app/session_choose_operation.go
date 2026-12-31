package app

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/marciojalber/icode/src/ds"
	"github.com/marciojalber/icode/src/ui"
)

// sessionHome draws the home session
func (a *App) sessionChooseOperation() *fyne.Container {
	app := a.config.Apps[a.AppChosen]
	objects := make([]fyne.CanvasObject, 0, len(a.config.Apps)+3)

	// App title
	objects = append(objects, widget.NewLabel("App:"))

	// Choose another app
	reloadBtn := widget.NewButtonWithIcon(app.Name, theme.NavigateBackIcon(), func() {
		a.loadOperations()
		a.navigateTo(0)
	})
	reloadBtn.Importance = widget.HighImportance
	objects = append(objects, reloadBtn)
	objects = append(objects, ui.FixedVSpace(1))

	// Action title
	objects = append(objects, widget.NewLabel("Select one action:"))

	// Operations
	for i, oper := range app.Operations {
		objects = append(objects, widget.NewButton(oper.Name, func() {
			a.navigateTo(uint8(i) + 10)
		}))
	}

	// Logs
	actions := make([]fyne.CanvasObject, 0, len(a.logs[a.AppChosen])+1)
	actions = append(actions, canvas.NewText("", theme.Color(theme.ColorNameForeground)))
	for i := len(a.logs[a.AppChosen]) - 1; i >= 0; i-- {
		actions = append(actions, container.NewHBox(
			canvas.NewText(a.logs[a.AppChosen][i].Action, theme.Color(theme.ColorNameForeground)),
			widget.NewButtonWithIcon("", theme.VisibilityIcon(), a.openActionLog(i)),
		))
	}

	// Clear button
	historyContainer := container.NewVBox(actions...)
	btnClear := widget.NewButtonWithIcon("Clear", theme.ContentClearIcon(), func() {
		a.logs[a.AppChosen] = []ds.ActionLog{}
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
					ui.NewPanel(fmt.Sprintf("Actions History (%d)", len(a.logs[a.AppChosen])), historyContainer),
				),
			),
			container.NewHBox(
				btnClear,
				layout.NewSpacer(),
			),
		),
	)
}

// openActionLog opens the dialog to detail actions of some operation
func (a *App) openActionLog(idx int) func() {
	return func() {
		message := widget.NewLabel(strings.Join(a.logs[a.AppChosen][idx].Output, "\n"))
		message.Alignment = fyne.TextAlignLeading
		// message.Wrapping = fyne.TextWrapWord

		dlg := dialog.NewCustom(
			"Action Output",
			"Close",
			message,
			a.window,
		)

		dlg.Show()
	}
}
