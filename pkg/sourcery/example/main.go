package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
	_ "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/example/api"
)

//go:embed ui/*
var uiFS embed.FS

func main() {
	ui, e := fs.Sub(uiFS, "ui")
	if e != nil {
		log.Fatal(e)
	}

	// The ./ui folder will contain our frontend files.
	// The base path will be navigated too on start up,
	// i.e. index.html.
	AppServerHandler("/", http.FileServerFS(ui))

	AppTitle("Example App")

	if e := AppRun(true); e != nil {
		log.Fatal(e)
	}
}
