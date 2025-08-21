package fyne

import "fyne.io/fyne/v2/container"

func AppTab(TabItem []*container.TabItem) *container.AppTabs {
	appTabs := container.NewAppTabs()
	for _, tabItem := range TabItem {
		appTabs.Append(tabItem)
	}
	return appTabs
}
