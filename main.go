package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	home, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	app := openGopherCoreApp(filepath.Join(home, "GopherCore"))
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "GOPHER CORE · 体素计算机星球攻防战",
			Width:     1380,
			Height:    840,
			MinWidth:  1060,
			MinHeight: 680,
			Content:   ui.View(app.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
