package fyne

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func Scroll(c fyne.CanvasObject) *container.Scroll {
	return container.NewScroll(c)
}
