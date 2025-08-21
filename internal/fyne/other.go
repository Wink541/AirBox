package fyne

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func VBox(c fyne.CanvasObject) *fyne.Container {
	return container.NewVBox(c)
}
