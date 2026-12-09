package app

import (
	"io/fs"
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

func Run(ui fs.FS) {
	sourcery.Debug()
	sourcery.Title("Randall's Spellbook")
	sourcery.Size(1000, 720)
	sourcery.Handle("/", http.FileServerFS(ui))
	sourcery.Launch()
}
