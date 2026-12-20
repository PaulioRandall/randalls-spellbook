package app

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/sourcerer"
)

var global *sourcerer.Sourcerer

func Run(ui fs.FS) {
	w := webview.New(true)
	w.SetTitle("Randall's Spellbook")
	w.SetSize(1000, 720, webview.HintNone)

	s := sourcerer.New(w)
	s.ServerHandler("/", http.FileServerFS(ui))

	p := &Project{}
	s.Recieve("Project.Open", p.Open)
	s.Recieve("Project.Close", p.Close)
	s.Recieve("Project.Path", p.Path)
	s.Recieve("Project.SetCurrentMedia", p.SetCurrentMedia)
	s.Recieve("Project.GetCurrentMedia", p.GetCurrentMedia)
	s.Recieve("Project.ListMedia", p.ListMedia)
	s.Recieve("Project.GetMediaById", p.GetMediaById)
	s.Recieve("Project.DeleteMedia", p.DeleteMedia)
	s.Recieve("Project.AddMedia", p.AddMedia)
	s.ServerFunc("/media/", ServeMedia)
	global = s

	s.Recieve("FilePicker.DoesFileExist", DoesFileExist)
	s.Recieve("FilePicker.ListFilesInDir", ListFilesInDir)

	if e := s.Run(); e != nil {
		log.Println(e)
	}
}
