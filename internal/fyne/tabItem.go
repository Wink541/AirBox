package fyne

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func TabItem(Button []*widget.Button, tag string, column int) *container.TabItem {
	grid := container.NewGridWithColumns(column)
	for _, button := range Button {
		grid.Add(button)
	}
	vBox := VBox(grid)
	scroll := Scroll(vBox)
	scroll.SetMinSize(fyne.NewSize(1200, 800))
	return container.NewTabItemWithIcon(tag, nil, scroll)
}
