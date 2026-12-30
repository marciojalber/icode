package ds

import "fyne.io/fyne/v2/widget"

type InputList struct {
	Identifiers []InputIdentifier
	Entries     []*widget.Entry
	Checks      []*widget.Check
}
