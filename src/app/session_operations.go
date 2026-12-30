package app

import (
	"os/exec"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/marciojalber/icode/src/ds"
	"github.com/marciojalber/icode/src/helpers"
	"github.com/marciojalber/icode/src/ui"
)

// drawOperation draws the page to execute operations
func (a *App) sessionOperation() *fyne.Container {
	cmdObject := widget.NewLabel("")
	cmdObject.Wrapping = fyne.TextWrapWord
	oper := a.config.Operations[a.pageIdx-1]
	res := container.NewVBox(widget.NewLabel(oper.Name))
	inputList := ds.InputList{
		Identifiers: make([]ds.InputIdentifier, len(oper.Params)),
		Entries:     make([]*widget.Entry, 0, len(oper.Params)/2+1),
		Checks:      make([]*widget.Check, 0, len(oper.Params)/2+1),
	}

	btnExecute := widget.NewButtonWithIcon(
		"Execute",
		theme.ConfirmIcon(),
		a.executeFunc(inputList),
	)
	btnExecute.Importance = widget.HighImportance

	for i, param := range oper.Params {
		if !param.IsFlag {
			entry := widget.NewEntry()
			entry.SetPlaceHolder(param.Label)
			inputList.Identifiers[i] = ds.InputIdentifier{
				IsFlag: param.IsFlag,
				Index:  len(inputList.Entries),
			}
			inputList.Entries = append(inputList.Entries, entry)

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
					a.validateEntries(inputList, btnExecute, cmdObject)
				}
			}
		} else {
			check := widget.NewCheck(param.Label, nil)
			inputList.Identifiers[i] = ds.InputIdentifier{
				IsFlag: param.IsFlag,
				Index:  len(inputList.Checks),
			}
			inputList.Checks = append(inputList.Checks, check)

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
					a.validateEntries(inputList, btnExecute, cmdObject)
				}
			}
		}
	}

	a.validateEntries(inputList, btnExecute, cmdObject)

	res.Objects = append(res.Objects,
		container.NewHBox(
			widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), func() {
				a.navigateTo(0)
			}),
			layout.NewSpacer(),
			btnExecute,
		),
		ui.FixedVSpace(1),
		ui.NewPanel("Commands of the action:", container.NewVBox(
			widget.NewLabel("- cd "+oper.Dir),
			cmdObject,
		)),
	)

	return res
}

// validateEntries validates the required entries
func (a *App) validateEntries(inputList ds.InputList, btnExecute *widget.Button, cmdObject *widget.Label) {
	oper := a.config.Operations[a.pageIdx-1]
	enabled := true

	for i, input := range inputList.Identifiers {
		idx := input.Index
		if !oper.Params[i].Required {
			continue
		}

		if input.IsFlag && inputList.Checks[idx].Checked {
			continue
		}

		if !input.IsFlag && strings.TrimSpace(inputList.Entries[idx].Text) != "" {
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

	text, _, _ := a.composeCommand(inputList)
	cmdObject.SetText("- " + text)
}

// executeFunc executes the registred operation
func (a *App) executeFunc(inputList ds.InputList) func() {
	return func() {
		// Mounts the dialog of executing
		oper := a.config.Operations[a.pageIdx-1]
		dlg := dialog.NewCustomWithoutButtons(
			"Working",
			widget.NewProgressBarInfinite(),
			a.window,
		)
		dlg.Show()

		go func() {
			// New action log
			actionLog := ds.ActionLog{
				Action: helpers.Time() + "#" + oper.Name,
				Output: []string{},
			}

			// Define the dir to of entry point
			if oper.Dir != "" {
				actionLog.Output = append(actionLog.Output, helpers.Time()+"cd "+oper.Dir)
			}

			// Mounts and executes the main command
			cmdText, cmd, params := a.composeCommand(inputList)
			actionLog.Output = append(actionLog.Output, helpers.Time()+cmdText)
			osCmd := exec.Command(cmd, params...)
			if oper.Dir != "" {
				osCmd.Dir = oper.Dir
			}

			Output, err := osCmd.CombinedOutput()
			lines := strings.Split(strings.TrimSpace(string(Output)), "\n")
			for _, line := range lines {
				actionLog.Output = append(actionLog.Output, "    "+line)
			}

			if err != nil {
				actionLog.Output = append(actionLog.Output, helpers.Time()+err.Error())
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
		message := widget.NewLabel(strings.Join(a.logs[idx].Output, "\n"))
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

func (a *App) composeCommand(inputList ds.InputList) (string, string, []string) {
	oper := a.config.Operations[a.pageIdx-1]
	cmdText := oper.Cmd[0]
	cmd := oper.Cmd[0]
	params := oper.Cmd[1:]

	for i, input := range inputList.Identifiers {
		idx := input.Index
		if !input.IsFlag {
			val := strings.TrimSpace(inputList.Entries[idx].Text)
			if val != "" {
				params = append(params, oper.Params[i].Param, val)
			}
		} else if inputList.Checks[idx].Checked {
			params = append(params, oper.Params[i].Param, "true")
		}
	}

	for _, param := range params {
		if !strings.Contains(param, " ") {
			cmdText += " " + param
		} else {
			cmdText += " \"" + param + "\""
		}
	}

	return cmdText, cmd, params
}
