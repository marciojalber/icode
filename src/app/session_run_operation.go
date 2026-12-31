package app

import (
	"os/exec"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
func (a *App) sessionRunOperation() *fyne.Container {
	oper := a.config.Apps[a.AppChosen].Operations[a.pageIdx-10]

	cmdObject := widget.NewLabel("")
	cmdObject.Wrapping = fyne.TextWrapWord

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

	appTitle := canvas.NewText(a.config.Apps[a.AppChosen].Name, theme.Color(theme.ColorNameForeground))
	appTitle.TextSize = 20
	appTitle.TextStyle = fyne.TextStyle{Bold: true}

	res := container.NewVBox(
		appTitle,
		canvas.NewText(oper.Name, theme.Color(theme.ColorNameForeground)),
		ui.FixedVSpace(3),
	)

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
				fyne.NewSize(260, entry.MinSize().Height),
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

	dir := a.config.Apps[a.AppChosen].Dir
	if oper.Dir != "" {
		dir = oper.Dir
	}

	res.Objects = append(res.Objects,
		container.NewHBox(
			widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), func() {
				a.navigateTo(1)
			}),
			layout.NewSpacer(),
			btnExecute,
		),
		ui.FixedVSpace(1),
		ui.NewPanel("Commands of the action:", container.NewVBox(
			widget.NewLabel("- cd "+dir),
			cmdObject,
		)),
	)

	return res
}

// validateEntries validates the required entries
func (a *App) validateEntries(inputList ds.InputList, btnExecute *widget.Button, cmdObject *widget.Label) {
	oper := a.config.Apps[a.AppChosen].Operations[a.pageIdx-10]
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
		oper := a.config.Apps[a.AppChosen].Operations[a.pageIdx-10]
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
			dir := a.config.Apps[a.AppChosen].Dir
			if oper.Dir != "" {
				dir = oper.Dir
			}

			actionLog.Output = append(actionLog.Output, helpers.Time()+"cd "+dir)

			// Mounts and executes the main command
			cmdText, cmd, params := a.composeCommand(inputList)
			actionLog.Output = append(actionLog.Output, helpers.Time()+cmdText)
			osCmd := exec.Command(cmd, params...)
			osCmd.Dir = dir

			Output, err := osCmd.CombinedOutput()
			lines := strings.Split(strings.TrimSpace(string(Output)), "\n")
			for _, line := range lines {
				actionLog.Output = append(actionLog.Output, "    "+line)
			}

			if err != nil {
				actionLog.Output = append(actionLog.Output, helpers.Time()+err.Error())
			}

			// Adds the action log
			a.logs[a.AppChosen] = append(a.logs[a.AppChosen], actionLog)

			// Finishs the execution
			fyne.Do(func() {
				dlg.Dismiss()
				a.navigateTo(1)
			})
		}()
	}
}

func (a *App) composeCommand(inputList ds.InputList) (string, string, []string) {
	oper := a.config.Apps[a.AppChosen].Operations[a.pageIdx-10]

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
