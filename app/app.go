package app

import (
	"io/fs"
	"log"
	"net/http"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Run(ui fs.FS) {
	//w := webview.New(true)
	//w.SetTitle("Randall's Spellbook")
	//w.SetSize(1000, 720, webview.HintNone)

	AppServerHandler("/", http.FileServerFS(ui))
	AppServerFunc("/media/", ServeMedia)

	p := &Project{}
	AppRespond("Project.Open", p.Open)
	AppRespond("Project.Close", p.Close)
	AppRespond("Project.Path", p.Path)
	AppRespond("Project.SetCurrentMedia", p.SetCurrentMedia)
	AppRespond("Project.GetCurrentMedia", p.GetCurrentMedia)
	AppRespond("Project.ListMedia", p.ListMedia)
	AppRespond("Project.GetMediaById", p.GetMediaById)
	AppRespond("Project.DeleteMedia", p.DeleteMedia)
	AppRespond("Project.AddMedia", p.AddMedia)

	AppRespond("FilePicker.DoesFileExist", DoesFileExist)
	AppRespond("FilePicker.ListFilesInDir", ListFilesInDir)

	if e := AppRun(true); e != nil {
		log.Println(e)
	}
}
