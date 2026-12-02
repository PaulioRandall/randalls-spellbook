package example

import (
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
	"github.com/PaulioRandall/randalls-spellbook/pkg/stormy"
)

func init() {
	sourcery.Preply("database:open", dbOpen)
	sourcery.Preply("database:close", dbClose)
	sourcery.Preply("database:list", dbList)
	sourcery.Preply("database:get", dbGet)
	sourcery.Preply("database:put", dbPut)
	sourcery.Preply("database:del", dbDel)
}

var st *stormy.Stormy

func dbOpen(_ sourcery.Message) (any, error) {
	return nil, nil
}

func dbClose(_ sourcery.Message) (any, error) {
	return nil, nil
}

func dbList(_ sourcery.Message) (any, error) {
	return nil, nil
}

func dbGet(_ sourcery.Message) (any, error) {
	return nil, nil
}

func dbPut(_ sourcery.Message) (any, error) {
	return nil, nil
}

func dbDel(_ sourcery.Message) (any, error) {
	return nil, nil
}
