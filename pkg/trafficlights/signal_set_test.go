package trafficlights

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_SignalSet_1(t *testing.T) {
	// Setting signal heads green and red.

	ss := NewSignalSet("started", "finished")
	started := ss.Get("started")
	finished := ss.Get("finished")

	require.Equal(t, false, started.IsGreen())
	require.Equal(t, false, finished.IsGreen())

	ss.SetGreen("started")
	require.Equal(t, true, started.IsGreen())
	require.Equal(t, false, finished.IsGreen())

	ss.SetGreen("finished")
	require.Equal(t, true, started.IsGreen())
	require.Equal(t, true, finished.IsGreen())

	ss.SetRed("started", "finished")
	require.Equal(t, false, started.IsGreen())
	require.Equal(t, false, finished.IsGreen())
}

func Test_SignalSet_2(t *testing.T) {
	// Waiting and signalling.

	ss := NewSignalSet("started", "finished")
	started := ss.Get("started")
	finished := ss.Get("finished")

	require.Equal(t, true, started.IsRed())
	require.Equal(t, true, finished.IsRed())

	go func() {
		ss.SetGreen("started")
		time.Sleep(10 * time.Millisecond)
		ss.SetGreen("finished")
	}()

	ss.WaitForGreen("started")
	require.Equal(t, false, started.IsRed())
	require.Equal(t, true, finished.IsRed())

	ss.WaitForGreen("finished")
	require.Equal(t, false, started.IsRed())
	require.Equal(t, false, finished.IsRed())
}

func Test_SignalSet_3(t *testing.T) {
	// AnyGreens and AnyReds.

	names := []string{"A", "B", "C", "D"}
	greens := []string{"A", "C"}
	reds := []string{"B", "D"}

	ss := NewSignalSet(names...)
	ss.SetGreen(greens...)

	require.Equal(t, true, ss.AnyGreens(names...))
	require.Equal(t, true, ss.AnyReds(names...))

	require.Equal(t, false, ss.AnyGreens(reds...))
	require.Equal(t, false, ss.AnyReds(greens...))
}

func Test_SignalSet_4(t *testing.T) {
	// NameGreens and NameReds.

	names := []string{"A", "B", "C", "D"}
	greens := []string{"A", "C"}
	reds := []string{"B", "D"}

	ss := NewSignalSet(names...)
	ss.SetGreen(greens...)

	require.Equal(t, greens, ss.NameGreens(names...))
	require.Equal(t, reds, ss.NameReds(names...))

	require.Equal(t, []string(nil), ss.NameGreens(reds...))
	require.Equal(t, []string(nil), ss.NameReds(greens...))
}

func Test_SignalSet_5(t *testing.T) {
	// Names and NamesSorted.

	names := []string{"C", "A", "D", "B"}
	ss := NewSignalSet(names...)

	require.Contains(t, ss.Names(), "A")
	require.Contains(t, ss.Names(), "B")
	require.Contains(t, ss.Names(), "C")
	require.Contains(t, ss.Names(), "D")
	require.Equal(t, 4, len(ss.Names()))

	require.Equal(t,
		[]string{"A", "B", "C", "D"},
		ss.NamesSorted(),
	)
}

func Test_SignalSet_6(t *testing.T) {
	// Create and CreateOrSetRed.

	ss := NewSignalSet()

	ss.Create("A")
	require.NotNil(t, ss.Get("A"))

	ss.Get("A").SetGreen()
	ss.CreateOrSetRed("A", "B")

	require.NotNil(t, ss.Get("A"))
	require.NotNil(t, ss.Get("B"))

	require.Equal(t, true, ss.Get("A").IsRed())
	require.Equal(t, true, ss.Get("B").IsRed())
}

func Test_SignalSet_7(t *testing.T) {
	// Add SignalHead.

	ss := NewSignalSet()
	A := NewSignalHead()

	ss.Add("A", A)
	require.Equal(t, A, ss.Get("A"))
	require.Panics(t, func() {
		ss.Add("A", A)
	})
}

func Test_SignalSet_8(t *testing.T) {
	// Delete SignalHead.

	ss := NewSignalSet("A", "B")

	ss.Delete("A")

	require.Nil(t, ss.Get("A"))
	require.NotNil(t, ss.Get("B"))
}
