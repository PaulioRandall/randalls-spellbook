package process

type State int

const (
	StateUnstarted State = iota
	StateStarting
	StateRunning
	StateStopping
	StateStopped
	StateShutdown
)

// ReadonlyProcessState exposes read functions of a
// [ProcessState].
type ReadonlyProcessState interface {
	Get() State
	IsUnstarted() bool
	IsStarting() bool
	IsRunning() bool
	IsStopping() bool
	IsStopped() bool
	IsShutdown() bool
}

type ProcessState struct {
	state State
}

func (ps *ProcessState) Get() State {
	return ps.state
}

func (ps *ProcessState) IsUnstarted() bool {
	return ps.state == StateUnstarted
}

func (ps *ProcessState) IsStarting() bool {
	return ps.state == StateStarting
}

func (ps *ProcessState) IsRunning() bool {
	return ps.state == StateRunning
}

func (ps *ProcessState) IsStopping() bool {
	return ps.state == StateStopping
}

func (ps *ProcessState) IsStopped() bool {
	return ps.state == StateStopped
}

func (ps *ProcessState) IsShutdown() bool {
	return ps.state == StateShutdown
}

func (ps *ProcessState) HasBeenStarted() bool {
	return ps.state >= StateStarting
}

func (ps *ProcessState) HasBeenStopped() bool {
	return ps.state >= StateStopping
}

func (ps *ProcessState) Set(s State) {
	ps.state = s
}

func (ps *ProcessState) SetUnstarted() {
	ps.state = StateUnstarted
}

func (ps *ProcessState) SetStarting() {
	ps.state = StateStarting
}

func (ps *ProcessState) SetRunning() {
	ps.state = StateRunning
}

func (ps *ProcessState) SetStopping() {
	ps.state = StateStopping
}

func (ps *ProcessState) SetStopped() {
	ps.state = StateStopped
}

func (ps *ProcessState) SetShutdown() {
	ps.state = StateShutdown
}
