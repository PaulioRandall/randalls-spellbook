package app

import (
	"errors"

	. "github.com/PaulioRandall/sourcery-go"
	"github.com/PaulioRandall/stormy-go"
)

const databaseVersion = 0

type database struct {
	path string
	st   *stormy.Stormy
}

type Project struct {
	ID              string
	DatabaseVersion int
}

var db *database

func init() {
	AppRespond("NewProject", NewProject)
	AppRespond("OpenProject", OpenProject)
	AppRespond("CloseProject", CloseProject)
	AppRespond("DatabasePath", DatabasePath)
	AppRespond("ProjectInfo", ProjectInfo)
}

func NewProject(path string) (Project, error) {
	mutex.Lock()
	defer mutex.Unlock()

	e := openProject(path)
	if e != nil {
		return Project{}, e
	}

	p := Project{
		ID:              randomEntityId(),
		DatabaseVersion: databaseVersion,
	}

	return p, db.st.Put(p)
}

func OpenProject(path string) error {
	mutex.Lock()
	defer mutex.Unlock()
	return openProject(path)
}

func openProject(path string) error {
	if db != nil {
		return errors.New("[OpenProject] A project is already open")
	}

	st, e := stormy.Open(path)
	if e != nil {
		return e
	}

	db = &database{
		path: path,
		st:   st,
	}

	return nil
}

func CloseProject() error {
	mutex.Lock()
	defer mutex.Unlock()

	if db == nil {
		return nil
	}

	defer func() {
		db = nil
	}()

	return db.st.Close()
}

func ProjectInfo() (Project, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if db == nil {
		return Project{}, errors.New("[ProjectInfo] Project not open")
	}

	p, _, e := db.st.Get(Project{}, "1 = 1")
	return p, e
}

func DatabasePath() string {
	mutex.RLock()
	defer mutex.RUnlock()

	if db != nil {
		return db.path
	}

	return ""
}
