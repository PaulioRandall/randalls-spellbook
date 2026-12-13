package app

import (
	"io/fs"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	AppServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	AppBackendOn("Project.Open", p.Open)
	AppBackendOn("Project.Close", p.Close)
	AppBackendOn("Project.Path", p.Path)
	AppBackendOn("Project.SetCurrentMedia", p.SetCurrentMedia)
	AppBackendOn("Project.GetCurrentMedia", p.GetCurrentMedia)
	AppBackendOn("Project.ListMedia", p.ListMedia)
	AppBackendOn("Project.GetMediaById", p.GetMediaById)
	AppBackendOn("Project.DeleteMedia", p.DeleteMedia)
	AppBackendOn("Project.AddMedia", p.AddMedia)
	AppServerFunc("/media/", ServeMedia)

	AppBackendOn("FilePicker.DoesFileExist", DoesFileExist)
	AppBackendOn("FilePicker.ListFilesInDir", ListFilesInDir)

	AppWindowDebug()
	AppWindowTitle("Randall's Spellbook")
	AppWindowSize(1000, 720)

	AppRuntimeStart()
}
