package app

import (
	"io/fs"
	"log"
	"net/http"
	"sync"

	"github.com/google/uuid"

	. "github.com/PaulioRandall/sourcery-go"
)

var mutex sync.RWMutex

func randomEntityId() string {
	return uuid.New().String()
}

func Run(ui fs.FS) {
	AppServerHandler("/", http.FileServerFS(ui))

	// --- Window Options ---
	AppTitle("Randall's Spellbook")
	AppSize(1000, 720, AppHintNone)

	if e := AppRun(true); e != nil {
		log.Println(e)
	}
}
