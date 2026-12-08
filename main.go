package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	_ "github.com/PaulioRandall/randalls-spellbook/business"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

//go:embed ui/build/*
var webFiles embed.FS

func main() {
	uiFiles, e := fs.Sub(webFiles, "ui/build")
	if e != nil {
		log.Fatal(e)
	}

	sourcery.Debug()
	sourcery.Title("Randall's Spellbook")
	sourcery.Size(1000, 720)
	sourcery.Handle("/", http.FileServerFS(uiFiles))

	sourcery.Launch()
}
