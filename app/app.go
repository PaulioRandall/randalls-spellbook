package app

import (
	"io/fs"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	AppServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	AppMessageRespond("Project.Open", p.Open)
	AppMessageRespond("Project.Close", p.Close)
	AppMessageRespond("Project.Path", p.Path)
	AppMessageRespond("Project.ListMedia", p.ListMedia)
	AppMessageRespond("Project.GetMediaById", p.GetMediaById)
	AppMessageRespond("Project.DeleteMedia", p.DeleteMedia)
	AppServerFunc("/media/", ServeMedia)

	AppMessageRespond("FilePicker.DoesFileExist", DoesFileExist)
	AppMessageRespond("FilePicker.ListFilesInDir", ListFilesInDir)

	AppOptionDebug()
	AppOptionTitle("Randall's Spellbook")
	AppOptionSize(1000, 720)

	AppLaunch()
}
