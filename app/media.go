package app

import (
	"errors"
	"log"
	"path/filepath"
	"strings"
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

// MediaTypeVideo is only used by video implementations
// of Media.
const (
	MediaTypeVideo string = "video"
)

var (
	currentMediaId string
)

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

func GetCurrentMediaId() string {
	return currentMediaId
}

func GetCurrentMedia() (any, error) {
	if currentMediaId == "" {
		return nil, nil
	} else {
		return GetMediaById(currentMediaId)
	}
}

func SetCurrentMedia(id string) error {
	if id == "" {
		currentMediaId = ""
		return nil
	}

	mAny, e := GetMediaById(id)
	m, _ := mAny.(Media)

	if e != nil {
		return e
	}

	if m == (Media{}) {
		currentMediaId = ""
		log.Printf("Can't set current media because media not found. ID '%s'\n", id)
	} else {
		currentMediaId = m.EntityId
	}

	return nil
}

func ListMedia() (any, error) {
	return db.List(Media{}, "")
}

func AddMedia(m Media) (any, error) {
	m, e := m.Clean()
	if e == nil {
		e = db.Put(m)
	}
	return any(m), e
}

func GetMediaById(id string) (any, error) {
	m, _, e := db.Get(Media{}, "EntityId = ?", id)
	return any(m), e
}

func DeleteMedia(id string) (any, error) {
	return nil, db.Delete(Media{}, "EntityId = ?", id)
}
