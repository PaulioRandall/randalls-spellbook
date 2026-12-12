package app

import (
	"github.com/PaulioRandall/randalls-spellbook/pkg/sin"
	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
	"github.com/PaulioRandall/randalls-spellbook/pkg/stormy"
)

type Project struct {
	path           string
	db             *stormy.Stormy
	currentMediaId string
}

func (p *Project) Open(msg MessageData) (any, error) {
	path, ok := msg.Arg[string](0)

	if !ok {
		return nil, sin.Err("Message to Project.Open is missing path")
	}

	if p.db != nil {
		p.Close(MessageData{})
	}

	db, e := stormy.Open(path)

	if e != nil {
		return nil, e
	}

	p.path = path
	p.db = db
	return nil, nil
}

func (p *Project) Close(_ MessageData) (any, error) {
	if p.db == nil {
		return nil, nil
	}

	defer func() {
		p.path = ""
		p.db = nil
	}()

	return nil, p.db.Close()
}

func (p *Project) Path(_ MessageData) (any, error) {
	return p.path, nil
}
