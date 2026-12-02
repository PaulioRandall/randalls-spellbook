package example

import (
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
	"github.com/PaulioRandall/randalls-spellbook/pkg/stormy"
)

func init() {
	sourcery.Respond("database:open", dbOpen)
	sourcery.Respond("database:close", dbClose)
	sourcery.Respond("database:list", dbList)
	sourcery.Respond("database:get", dbGet)
	sourcery.Respond("database:put", dbPut)
	sourcery.Respond("database:del", dbDel)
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
