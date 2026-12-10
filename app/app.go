package app

import (
	"io/fs"
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

func Run(ui fs.FS) {
	sourcery.OptionDebug()
	sourcery.OptionTitle("Randall's Spellbook")
	sourcery.OptionSize(1000, 720)
	sourcery.ServerHandler("/", http.FileServerFS(ui))
	sourcery.Launch()
}
