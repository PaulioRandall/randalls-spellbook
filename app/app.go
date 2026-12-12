package app

import (
	"io/fs"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	AppServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	AppMessageResponse("Project.Open", p.Open)
	AppMessageResponse("Project.Close", p.Close)
	AppMessageResponse("Project.Path", p.Path)
	AppMessageResponse("Project.ListMedia", p.ListMedia)
	AppMessageResponse("Project.GetMediaById", p.GetMediaById)
	AppMessageResponse("Project.DeleteMedia", p.DeleteMedia)
	AppServerFunc("/media/", ServeMedia)

	AppMessageResponse("FilePicker.DoesFileExist", DoesFileExist)
	AppMessageResponse("FilePicker.ListFilesInDir", ListFilesInDir)

	AppOptionDebug()
	AppOptionTitle("Randall's Spellbook")
	AppOptionSize(1000, 720)

	AppRuntimeLaunch()
}
