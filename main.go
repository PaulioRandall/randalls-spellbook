package main

import (
	"embed"
	"io/fs"
	"log"

	app "github.com/PaulioRandall/randalls-spellbook/app"
)

//go:embed ui/build/*
var webFiles embed.FS

func main() {
	ui, e := fs.Sub(webFiles, "ui/build")
	if e != nil {
		log.Fatal(e)
	}

	app.Run(ui)
}
