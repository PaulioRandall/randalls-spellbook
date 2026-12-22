package api

import (
	"slices"
	"sync"
	"time"

	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

type message struct {
	Text string
	Time string
}

var (
	mutex          = sync.Mutex{}
	messageHistory = []message{}
)

func init() {
	AppRespond("broadcastMessage", broadcastMessage)
	AppRespond("clearMessageHistory", clearMessageHistory)
}

func broadcastMessage(text string) {
	mutex.Lock()
	defer mutex.Unlock()

	m := message{
		Text: text,
		Time: time.Now().String(),
	}

	messageHistory = append(messageHistory, m)
	AppEvent("new-message", m)
	AppEvent("messages-updated", slices.Clone(messageHistory))
}

func clearMessageHistory() {
	mutex.Lock()
	defer mutex.Unlock()

	messageHistory = []message{}
	AppEvent("messages-updated", slices.Clone(messageHistory))
}
