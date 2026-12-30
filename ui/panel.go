package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

func NewPanel(title string, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	bg.CornerRadius = 10
	bg.StrokeColor = theme.Color(theme.ColorNameInnerWindowBorderInactive)
	bg.StrokeWidth = 1
	bg.StrokeColor = color.NRGBA{
		R: 200,
		G: 200,
		B: 200,
		A: 255,
	}

	header := canvas.NewText(title, theme.Color(theme.ColorNameForeground))
	header.TextSize = 18
	header.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	body := container.NewVBox(
		header,
		content,
	)

	return container.NewStack(
		bg,
		container.New(
			layout.NewCustomPaddedLayout(12, 12, 16, 16),
			body,
		),
	)
}
