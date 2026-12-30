package main

import (
	"fmt"
	"image/color"
	"os/exec"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/marciojalber/icode/config"
	"github.com/marciojalber/icode/helpers"
	"github.com/marciojalber/icode/ui"
)

// ActionLog is the struct to log actions
type ActionLog struct {
	action string
	output []string
}

// App is the struct to manage the App state
type App struct {
	window    fyne.Window
	pageIdx   int
	autofocus fyne.Focusable
	content   *fyne.Container
	logs      []ActionLog
}

// navigateTo changes the current page
func (a *App) navigateTo(pageIdx int) {
	a.pageIdx = pageIdx
	a.autofocus = nil

	var objects *fyne.Container

	switch a.pageIdx {
	case 0:
		objects = a.drawHome()

	default:
		objects = a.drawOperation()
	}

	a.content.Objects = []fyne.CanvasObject{
		container.NewCenter(objects),
	}

	// a.content.Refresh()

	a.window.Canvas().Focus(a.autofocus)
}

// Entry point
func main() {
	myApp := app.New()
	window := myApp.NewWindow("My Application")
	// myApp.Settings().SetTheme(theme.DarkTheme())

	application := &App{
		window: window,
	}

	application.content = container.NewStack()
	application.navigateTo(0)
	window.SetContent(application.content)
	window.Resize(fyne.NewSize(800, 500))
	window.ShowAndRun()
}

// drawHome draws the home page
func (a *App) drawHome() *fyne.Container {
	// It gets the options
	objects := make([]fyne.CanvasObject, 0, len(config.Operations)+1)
	objects = append(objects, widget.NewLabel("Select one action:"))
	for i, oper := range config.Operations {
		objects = append(objects, widget.NewButton(oper.Name, func() {
			a.navigateTo(i + 1)
		}))
	}

	// It gets the action logs
	actions := make([]fyne.CanvasObject, 0, len(a.logs)+1)
	actions = append(actions, canvas.NewText("", color.Black))
	for i := len(a.logs) - 1; i >= 0; i-- {
		actions = append(actions, container.NewHBox(
			canvas.NewText(a.logs[i].action, color.Black),
			widget.NewButtonWithIcon("", theme.VisibilityIcon(), a.openActionLog(i)),
		))
	}

	// Button to clear action logs
	historyContainer := container.NewVBox(actions...)
	btnClear := widget.NewButtonWithIcon("Clear", theme.ContentClearIcon(), func() {
		a.logs = []ActionLog{}
		historyContainer.Objects = []fyne.CanvasObject{}
	})
	if len(a.logs) == 0 {
		btnClear.Disable()
	}

	// It mounts the page
	return container.NewHBox(
		container.NewVBox(
			objects...,
		),
		canvas.NewRectangle(color.Transparent),
		canvas.NewRectangle(color.Transparent),
		canvas.NewRectangle(color.Transparent),
		canvas.NewRectangle(color.Transparent),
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

type InputIdentification struct {
	IsFlag bool
	Index  int
}

// drawOperation draws the page to execute operations
func (a *App) drawOperation() *fyne.Container {
	oper := config.Operations[a.pageIdx-1]
	res := container.NewVBox(widget.NewLabel(oper.Name))
	entries := make([]*widget.Entry, len(oper.Inputs)/2+1)
	checks := make([]*widget.Check, len(oper.Inputs)/2+1)
	inputs := make([]InputIdentification, len(oper.Inputs))

	btnExecute := widget.NewButtonWithIcon(
		"Execute",
		theme.ConfirmIcon(),
		a.executeFunc(entries, checks, inputs),
	)
	btnExecute.Importance = widget.HighImportance

	for i, param := range oper.Inputs {
		if !param.IsFlag {
			entry := widget.NewEntry()
			entry.SetPlaceHolder(param.Label)
			entries[len(entries)-1] = entry

			fixedEntry := container.NewGridWrap(
				fyne.NewSize(200, entry.MinSize().Height),
				entry,
			)
			res.Objects = append(res.Objects, fixedEntry)

			if i == 0 {
				a.autofocus = entry
			}

			if param.Required {
				entry.OnChanged = func(string) {
					a.validateEntries(entries, checks, inputs, btnExecute)
				}
			}
		} else {
			check := widget.NewCheck(param.Label, nil)
			checks[len(entries)-1] = check

			fixedEntry := container.NewGridWrap(
				fyne.NewSize(200, check.MinSize().Height),
				check,
			)
			res.Objects = append(res.Objects, fixedEntry)

			if i == 0 {
				a.autofocus = check
			}

			if param.Required {
				check.OnChanged = func(bool) {
					a.validateEntries(entries, checks, inputs, btnExecute)
				}
			}
		}
	}

	a.validateEntries(entries, checks, inputs, btnExecute)

	res.Objects = append(res.Objects,
		container.NewHBox(
			widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), func() {
				a.navigateTo(0)
			}),
			layout.NewSpacer(),
			btnExecute,
		),
	)

	return res
}

// validateEntries validates the required entries
func (a *App) validateEntries(entries []*widget.Entry, checks []*widget.Check, inputs []InputIdentification, btnExecute *widget.Button) {
	oper := config.Operations[a.pageIdx-1]
	enabled := true

	for i, input := range inputs {
		if !oper.Inputs[i].Required {
			continue
		}

		if input.IsFlag && checks[input.Index].Checked {
			continue
		}

		if !input.IsFlag && strings.TrimSpace(entries[i].Text) != "" {
			continue
		}

		enabled = false
		break
	}

	if enabled {
		btnExecute.Enable()
	} else {
		btnExecute.Disable()
	}
}

// executeFunc executes the registred operation
func (a *App) executeFunc(entries []*widget.Entry, checkboxes []*widget.Check, inputs []InputIdentification) func() {
	return func() {
		// Mounts the dialog of executing
		oper := config.Operations[a.pageIdx-1]
		dlg := dialog.NewCustomWithoutButtons(
			"Working",
			widget.NewProgressBarInfinite(),
			a.window,
		)
		dlg.Show()

		go func() {
			// New action log
			actionLog := ActionLog{
				action: helpers.Time() + "#" + oper.Name,
				output: []string{},
			}

			// Define the dir to of entry point
			if config.OperationsDir != "" {
				actionLog.output = append(actionLog.output, helpers.Time()+"cd "+config.OperationsDir)
			}

			// Executes the preparation codes
			hasErr := false
			for _, cmd := range config.PreOperations {
				actionLog.output = append(actionLog.output, helpers.Time()+cmd)
				cmdParts := strings.Split(cmd, " ")
				osCmd := exec.Command(cmdParts[0], cmdParts[1:]...)
				if config.OperationsDir != "" {
					osCmd.Dir = config.OperationsDir
				}

				output, err := osCmd.CombinedOutput()
				lines := strings.Split(strings.TrimSpace(string(output)), "\n")
				for _, line := range lines {
					actionLog.output = append(actionLog.output, "    "+line)
				}

				if err == nil {
					continue
				}

				actionLog.output = append(actionLog.output, err.Error())
				hasErr = true
				// fmt.Println(string(output))
				break
			}

			// Mounts and executes the main command
			if !hasErr {
				cmdText := oper.Cmd
				cmdParts := strings.Split(cmdText, " ")
				cmd := cmdParts[0]
				cmdParts = cmdParts[1:]
				for i, input := range inputs {
					if !input.IsFlag {
						val := strings.TrimSpace(entries[input.Index].Text)
						if val != "" {
							cmdParts = append(cmdParts, oper.Inputs[i].Param, val)
							cmdText += " " + oper.Inputs[i].Param + " \"" + val + "\""
						}
					} else {
						// @todo check
					}
				}
				actionLog.output = append(actionLog.output, helpers.Time()+cmdText)
				osCmd := exec.Command(cmd, cmdParts...)
				if config.OperationsDir != "" {
					osCmd.Dir = config.OperationsDir
				}

				output, err := osCmd.CombinedOutput()
				lines := strings.Split(strings.TrimSpace(string(output)), "\n")
				for _, line := range lines {
					actionLog.output = append(actionLog.output, "    "+line)
				}

				if err != nil {
					actionLog.output = append(actionLog.output, helpers.Time()+err.Error())
				}
			}

			// Adds the action log
			a.logs = append(a.logs, actionLog)

			// Finishs the execution
			fyne.Do(func() {
				dlg.Dismiss()
				a.navigateTo(0)
			})
		}()
	}
}

// openActionLog opens the dialog to detail actions of some operation
func (a *App) openActionLog(idx int) func() {
	return func() {
		message := widget.NewLabel(strings.Join(a.logs[idx].output, "\n"))
		message.Alignment = fyne.TextAlignLeading
		// message.Wrapping = fyne.TextWrapWord

		dlg := dialog.NewCustom(
			"Action output",
			"Close",
			message,
			a.window,
		)

		dlg.Show()
	}
}
