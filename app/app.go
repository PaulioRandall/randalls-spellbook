package app

import (
	"io/fs"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	AppServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	AppBackendHandle("Project.Open", p.Open)
	AppBackendHandle("Project.Close", p.Close)
	AppBackendHandle("Project.Path", p.Path)
	AppBackendHandle("Project.SetCurrentMedia", p.SetCurrentMedia)
	AppBackendHandle("Project.GetCurrentMedia", p.GetCurrentMedia)
	AppBackendHandle("Project.ListMedia", p.ListMedia)
	AppBackendHandle("Project.GetMediaById", p.GetMediaById)
	AppBackendHandle("Project.DeleteMedia", p.DeleteMedia)
	AppBackendHandle("Project.AddMedia", p.AddMedia)
	AppServerFunc("/media/", ServeMedia)

	AppBackendHandle("FilePicker.DoesFileExist", DoesFileExist)
	AppBackendHandle("FilePicker.ListFilesInDir", ListFilesInDir)

	AppWindowDebug()
	AppWindowTitle("Randall's Spellbook")
	AppWindowSize(1000, 720)

	AppRuntimeStart()
}
