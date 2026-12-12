package app

import (
	"io/fs"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	AppServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	AppMessageOn("Project.Open", p.Open)
	AppMessageOn("Project.Close", p.Close)
	AppMessageOn("Project.Path", p.Path)
	AppMessageOn("Project.SetCurrentMedia", p.SetCurrentMedia)
	AppMessageOn("Project.GetCurrentMedia", p.GetCurrentMedia)
	AppMessageOn("Project.ListMedia", p.ListMedia)
	AppMessageOn("Project.GetMediaById", p.GetMediaById)
	AppMessageOn("Project.DeleteMedia", p.DeleteMedia)
	AppMessageOn("Project.AddMedia", p.AddMedia)
	AppServerFunc("/media/", ServeMedia)

	AppMessageOn("FilePicker.DoesFileExist", DoesFileExist)
	AppMessageOn("FilePicker.ListFilesInDir", ListFilesInDir)

	AppWindowDebug()
	AppWindowTitle("Randall's Spellbook")
	AppWindowSize(1000, 720)

	AppRuntimeStart()
}
