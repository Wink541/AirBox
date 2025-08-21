package fyne

import (
	"AirBox/internal/models"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

func MainWindow(files []models.ProgramsFile) {
	a := app.New()
	w := a.NewWindow("Hello")

	var TabItems []*container.TabItem
	for _, file := range files {
		TabItems = append(TabItems, TabItem(Button(file.Buttons, file.BaseDir, file.DiyEnv), file.Tag, 4))
	}

	var appTab = AppTab(TabItems)
	MainBox := VBox(appTab)

	w.SetCloseIntercept(func() {
		a.Quit()
		os.Exit(0)
	})
	appTab.SetTabLocation(1)
	w.Resize(fyne.NewSize(1200, 800))
	w.SetContent(MainBox)
	w.ShowAndRun()
}
