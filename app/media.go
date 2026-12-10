package app

import (
	"errors"
	"log"
	"path/filepath"
	"strings"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sin"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

// MediaTypeVideo is only used by video implementations
// of Media.
const (
	MediaTypeVideo string = "video"
)

// Media holds information about a user defined media
// entity. It maps directly to a single table in the
// database.
type Media struct {
	// EntityId of the video.
	//
	// It must be unique within the project, never empty, and
	// never change.
	EntityId string

	// MediaType is type of the media, e.g. video, audio,
	// PDF, etc.
	MediaType string

	// Name is the user defined readable and meaningful name
	// for human users and AI agents. This is not the
	// filename, localPath is the filename.
	//
	// It must never be empty and should should be trimmed
	// of whitespace.
	Name string

	// Description is the user defined detailed explanation
	// of the video for human users and AI agents.
	//
	// It should compliment the Name field but is also
	// intended for general notes. It may be may be empty and
	// should should be trimmed of whitespace.
	Description string

	// LocalPath is the file path to the video file within
	// the local file system.
	LocalPath string
}

// Clean returns a new Media entity from an exsiting
// one ensuring all properties are valid. All values are
// trimmed and localPath is cleaned before being checked
// and assigned to the new media. If the EntityId is empty
// then a new one is allocated.
//
// If checks pass then the media is returned else an empty
// Media and an error. An error will occur if the Name or
// LocalPath are empty, or if LocalPath is not a valid
// absolute filepath.
//
// The existence of the file or file type are not checked
// but this may change in the future.
func (m Media) Clean() (Media, error) {
	m.EntityId = strings.TrimSpace(m.EntityId)
	m.Name = strings.TrimSpace(m.Name)
	m.Description = strings.TrimSpace(m.Description)
	m.LocalPath = strings.TrimSpace(m.LocalPath)

	if m.EntityId == "" {
		m.EntityId = randomEntityId()
	}

	if m.Name == "" {
		return Media{}, errors.New("Name must not be empty")
	}

	if m.LocalPath == "" {
		return Media{}, errors.New("LocalPath must not be empty")
	}

	m.LocalPath = filepath.Clean(m.LocalPath)
	if !filepath.IsAbs(m.LocalPath) {
		return Media{}, errors.New("LocalPath must be absolute")
	}

	return m, nil
}

func (p *Project) GetCurrentMediaId() string {
	return p.currentMediaId
}

func (p *Project) GetCurrentMedia() (any, error) {
	if p.currentMediaId == "" {
		return nil, nil
	} else {
		return p.GetMediaById(
			sourcery.MakeMessage("", p.currentMediaId),
		)
	}
}

func (p *Project) SetCurrentMedia(id string) error {
	if id == "" {
		p.currentMediaId = ""
		return nil
	}

	mAny, e := p.GetMediaById(
		sourcery.MakeMessage("", id),
	)
	m, _ := mAny.(Media)

	if e != nil {
		return e
	}

	if m == (Media{}) {
		p.currentMediaId = ""
		log.Printf("Can't set current media because media not found. ID '%s'\n", id)
	} else {
		p.currentMediaId = m.EntityId
	}

	return nil
}

func (p *Project) ListMedia(_ sourcery.MessageData) (any, error) {
	return p.db.List(Media{}, "")
}

func (p *Project) AddMedia(m Media) (any, error) {
	m, e := m.Clean()
	if e == nil {
		e = p.db.Put(m)
	}
	return any(m), e
}

func (p *Project) GetMediaById(msg sourcery.MessageData) (any, error) {
	id, ok := msg.Arg[string](0)
	if !ok {
		sin.Err("Project.GetMediaById requires an 'id'")
	}

	m, _, e := p.db.Get(Media{}, "EntityId = ?", id)
	return any(m), e
}

func (p *Project) DeleteMedia(msg sourcery.MessageData) (any, error) {
	id, ok := msg.Arg[string](0)
	if !ok {
		sin.Err("Project.DeleteMedia requires an 'id'")
	}

	return nil, p.db.Delete(Media{}, "EntityId = ?", id)
}
