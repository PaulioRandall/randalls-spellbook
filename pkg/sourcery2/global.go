package sourcery

var globalApp = makeApplication()

// --- Message Bus ---

func Receive(address string, handler MessageHandler) {
	globalApp.messageBus.Receive(address, handler)
}

func Resign(address string) {
	globalApp.messageBus.Resign(address)
}

func Query(address string, args ...any) (any, error) {
	return globalApp.messageBus.Query(address, args...)
}

func Send(address string, args ...any) {
	globalApp.messageBus.Send(address, args...)
}

// --- Event System ---

func SetEventQueueSize(size int) {
	globalApp.eventSystem.SetQueueSize(size)
}

func On(nameSpace, eventType string, listener EventListener) {
	globalApp.eventSystem.On(nameSpace, eventType, listener)
}

func Once(nameSpace, eventType string, listener EventListener) {
	globalApp.eventSystem.Once(nameSpace, eventType, listener)
}

func Off(nameSpace, eventType string) {
	globalApp.eventSystem.Off(nameSpace, eventType)
}

func Post(eventType string, args ...any) {
	globalApp.eventSystem.Post(eventType, args...)
}
