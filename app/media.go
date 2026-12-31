package app

import (
	"errors"
	"log"
	"path/filepath"
	"strings"

	"github.com/PaulioRandall/sin-go"
	. "github.com/PaulioRandall/sourcery-go"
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

func init() {
	AppRespond("SetCurrentMedia", SetCurrentMedia)
	AppRespond("GetCurrentMedia", GetCurrentMedia)
	AppRespond("ListMedia", ListMedia)
	AppRespond("GetMediaById", GetMediaById)
	AppRespond("DeleteMedia", DeleteMedia)
	AppRespond("AddMedia", AddMedia)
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

func GetCurrentMediaId() string {
	mutex.Lock()
	defer mutex.Unlock()

	return currentMediaId
}

func GetCurrentMedia() (Media, error) {
	mutex.Lock()
	defer mutex.Unlock()

	if currentMediaId == "" {
		return Media{}, nil
	} else {
		return getMediaById(currentMediaId)
	}
}

func SetCurrentMedia(id string) error {
	mutex.Lock()
	defer mutex.Unlock()

	if id == "" {
		currentMediaId = ""
		return nil
	}

	m, e := getMediaById(id)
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

func ListMedia() ([]Media, error) {
	mutex.Lock()
	defer mutex.Unlock()
	return db.st.List(Media{}, "")
}

func AddMedia(m Media) (Media, error) {
	mutex.Lock()
	defer mutex.Unlock()

	m, e := m.Clean()
	if e != nil {
		return Media{}, sin.Plunder(e).WrapErr(
			"AddMedia: failed to clean media",
		)
	}

	e = db.st.Put(m)
	if e != nil {
		return Media{}, sin.Plunder(e).WrapErr(
			"AddMedia: failed to put media into database",
		)
	}

	return m, nil
}

func GetMediaById(id string) (Media, error) {
	mutex.Lock()
	defer mutex.Unlock()
	return getMediaById(id)
}

func getMediaById(id string) (Media, error) {
	m, _, e := db.st.Get(Media{}, "EntityId = ?", id)
	return m, e
}

func DeleteMedia(id string) error {
	mutex.Lock()
	defer mutex.Unlock()

	return db.st.Delete(Media{}, "EntityId = ?", id)
}
