package app

import (
	"errors"
	"sync"

	"github.com/PaulioRandall/randalls-spellbook/pkg/stormy"
	//"github.com/PaulioRandall/randalls-spellbook/pkg/synk"
)

var (
	mutex  = sync.RWMutex{}
	dbPath string
	db     *stormy.Stormy
	//synk.NewVutex[database]()
)

type database struct {
	dbPath string
	db     *stormy.Stormy
}

func OpenDatabase(path string) error {
	mutex.Lock()
	defer mutex.Unlock()

	var e error

	if db != nil {
		CloseDatabase()
	}

	opendDB, e := stormy.Open(path)
	if e != nil {
		return e
	}

	dbPath = path
	db = opendDB
	return nil
}

func CloseDatabase() error {
	mutex.Lock()
	defer mutex.Unlock()

	if db == nil {
		return nil
	}

	defer func() {
		dbPath = ""
		db = nil
	}()

	return db.Close()
}

func DatabasePath() string {
	mutex.RLock()
	defer mutex.RUnlock()

	return dbPath
}

func doWithDB[T any](f func(db *stormy.Stormy) (T, error)) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if db == nil {
		var zero T
		return zero, errors.New("Database is not open")
	}

	return f(db)
}
