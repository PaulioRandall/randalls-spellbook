package app

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/google/uuid"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func randomEntityId() string {
	return uuid.New().String()
}

func Run(ui fs.FS) {
	// --- Window Options ---
	AppTitle("Randall's Spellbook")
	AppSize(1000, 720, AppHintNone)

	// --- UI Files ---
	AppServerHandler("/", http.FileServerFS(ui))

	// --- File/Folder Picking ---
	AppRespond("FilePicker.DoesFileExist", DoesFileExist)
	AppRespond("FilePicker.ListFilesInDir", ListFilesInDir)

	// --- Database ---
	AppRespond("OpenDatabase", OpenDatabase)
	AppRespond("CloseDatabase", CloseDatabase)
	AppRespond("DatabasePath", DatabasePath)

	// --- Media ---
	AppRespond("SetCurrentMedia", SetCurrentMedia)
	AppRespond("GetCurrentMedia", GetCurrentMedia)
	AppRespond("ListMedia", ListMedia)
	AppRespond("GetMediaById", GetMediaById)
	AppRespond("DeleteMedia", DeleteMedia)
	AppRespond("AddMedia", AddMedia)
	AppServerFunc("/media/", ServeMedia)

	if e := AppRun(true); e != nil {
		log.Println(e)
	}
}
