package example

import (
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
	"github.com/PaulioRandall/randalls-spellbook/pkg/stormy"
)

func init() {
	sourcery.Receive("database:open", dbOpen)
	sourcery.Receive("database:close", dbClose)
	sourcery.Receive("database:list", dbList)
	sourcery.Receive("database:get", dbGet)
	sourcery.Receive("database:put", dbPut)
	sourcery.Receive("database:del", dbDel)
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
