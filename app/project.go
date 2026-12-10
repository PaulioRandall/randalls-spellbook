package app

import (
	"github.com/PaulioRandall/randalls-spellbook/pkg/sin"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
	"github.com/PaulioRandall/randalls-spellbook/pkg/stormy"
)

type Project struct {
	path           string
	db             *stormy.Stormy
	currentMediaId string
}

func init() {
	p := &Project{}

	sourcery.ServerFunc("/media/", ServeMedia)

	sourcery.MessageHandle("Project.Open", p.Open)
	sourcery.MessageHandle("Project.Close", p.Close)
	sourcery.MessageHandle("Project.Path", p.Path)
	sourcery.MessageHandle("Project.ListMedia", p.ListMedia)
	sourcery.MessageHandle("Project.GetMediaById", p.GetMediaById)
	sourcery.MessageHandle("Project.DeleteMedia", p.DeleteMedia)
}

func (p *Project) Open(msg sourcery.MessageData) (any, error) {
	path, ok := msg.Arg[string](0)

	if !ok {
		return nil, sin.Err("Message to Project.Open is missing path")
	}

	if p.db != nil {
		p.Close(sourcery.MessageData{})
	}

	db, e := stormy.Open(path)

	if e != nil {
		return nil, e
	}

	p.path = path
	p.db = db
	return nil, nil
}

func (p *Project) Close(_ sourcery.MessageData) (any, error) {
	if p.db == nil {
		return nil, nil
	}

	defer func() {
		p.path = ""
		p.db = nil
	}()

	return nil, p.db.Close()
}

func (p *Project) Path(_ sourcery.MessageData) (any, error) {
	return p.path, nil
}
