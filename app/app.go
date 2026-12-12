package app

import (
	"io/fs"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	ServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	MessageHandle("Project.Open", p.Open)
	MessageHandle("Project.Close", p.Close)
	MessageHandle("Project.Path", p.Path)
	MessageHandle("Project.ListMedia", p.ListMedia)
	MessageHandle("Project.GetMediaById", p.GetMediaById)
	MessageHandle("Project.DeleteMedia", p.DeleteMedia)
	ServerFunc("/media/", ServeMedia)

	MessageHandle("FilePicker.DoesFileExist", DoesFileExist)
	MessageHandle("FilePicker.ListFilesInDir", ListFilesInDir)

	OptionDebug()
	OptionTitle("Randall's Spellbook")
	OptionSize(1000, 720)
	Launch()
}
