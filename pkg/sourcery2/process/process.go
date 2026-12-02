package process

import (
	"sync"
)

type SyncedEnvironment struct {
	state ProcessState
	mutex sync.Mutex
}

func (se *SyncedEnvironment) Do(f func(ps *ProcessState)) {
	se.mutex.Lock()
	defer se.mutex.Unlock()
	f(&se.state)
}
