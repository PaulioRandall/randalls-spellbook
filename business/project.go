package business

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

	sourcery.HandleFunc("/media/", ServeMedia)

	sourcery.Respond("Project.Open", p.Open)
	sourcery.Respond("Project.Close", p.Close)
	sourcery.Respond("Project.Path", p.Path)
	sourcery.Respond("Project.ListMedia", p.ListMedia)
	sourcery.Respond("Project.GetMediaById", p.GetMediaById)
	sourcery.Respond("Project.DeleteMedia", p.DeleteMedia)
}

func (p *Project) Open(msg sourcery.Message) (any, error) {
	path, ok := msg.Arg[string](0)

	if !ok {
		return nil, sin.Err("Message to Project.Open is missing path")
	}

	if p.db != nil {
		p.Close(sourcery.Message{})
	}

	db, e := stormy.Open(path)

	if e != nil {
		return nil, e
	}

	p.path = path
	p.db = db
	return nil, nil
}

func (p *Project) Close(_ sourcery.Message) (any, error) {
	if p.db == nil {
		return nil, nil
	}

	defer func() {
		p.path = ""
		p.db = nil
	}()

	return nil, p.db.Close()
}

func (p *Project) Path(_ sourcery.Message) (any, error) {
	return p.path, nil
}
