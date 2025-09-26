package main

import (
	"AirBox/cmd/app"
	_ "embed"
	"fmt"
	"os"
)

//go:embed src/fonts/YeZiGongChangTangYingHei-2.ttf
var _ []byte

func init() {
	err := os.Setenv("FYNE_FONT", "src/fonts/YeZiGongChangTangYingHei-2.ttf")
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	app.AirBox()
}
