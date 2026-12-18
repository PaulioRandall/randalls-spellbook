package synk

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_TrafficControl_1(t *testing.T) {
	// Setting traffic lights green and red.

	tc := NewTrafficControl("started", "finished")
	started := tc.Get("started")
	finished := tc.Get("finished")

	require.Equal(t, false, started.IsGreen())
	require.Equal(t, false, finished.IsGreen())

	tc.SetGreen("started")
	require.Equal(t, true, started.IsGreen())
	require.Equal(t, false, finished.IsGreen())

	tc.SetGreen("finished")
	require.Equal(t, true, started.IsGreen())
	require.Equal(t, true, finished.IsGreen())

	tc.SetRed("started", "finished")
	require.Equal(t, false, started.IsGreen())
	require.Equal(t, false, finished.IsGreen())
}

func Test_TrafficControl_2(t *testing.T) {
	// Waiting and signalling.

	tc := NewTrafficControl("started", "finished")
	started := tc.Get("started")
	finished := tc.Get("finished")

	require.Equal(t, true, started.IsRed())
	require.Equal(t, true, finished.IsRed())

	go func() {
		tc.SetGreen("started")
		time.Sleep(10 * time.Millisecond)
		tc.SetGreen("finished")
	}()

	tc.WaitForGreen("started")
	require.Equal(t, false, started.IsRed())
	require.Equal(t, true, finished.IsRed())

	tc.WaitForGreen("finished")
	require.Equal(t, false, started.IsRed())
	require.Equal(t, false, finished.IsRed())
}

func Test_TrafficControl_3(t *testing.T) {
	// AnyGreens and AnyReds.

	tc := NewTrafficControl("A", "B", "C", "D")
	greens := []string{"A", "C"}
	reds := []string{"B", "D"}

	tc.SetGreen(greens...)

	require.Equal(t, true, tc.AnyGreens())
	require.Equal(t, true, tc.AnyReds())

	require.Equal(t, false, tc.AnyGreens(reds...))
	require.Equal(t, false, tc.AnyReds(greens...))
}

func Test_TrafficControl_4(t *testing.T) {
	// NameGreens and NameReds.

	lights := []string{"A", "B", "C", "D"}
	greens := []string{"A", "C"}
	reds := []string{"B", "D"}

	tc := NewTrafficControl(lights...)
	tc.SetGreen(greens...)

	require.Equal(t, greens, tc.NameGreens(lights...))
	require.Equal(t, reds, tc.NameReds(lights...))

	require.Equal(t, []string(nil), tc.NameGreens(reds...))
	require.Equal(t, []string(nil), tc.NameReds(greens...))
}

func Test_TrafficControl_5(t *testing.T) {
	// Names and NamesSorted.

	tc := NewTrafficControl("C", "A", "D", "B")

	require.Contains(t, tc.Names(), "A")
	require.Contains(t, tc.Names(), "B")
	require.Contains(t, tc.Names(), "C")
	require.Contains(t, tc.Names(), "D")
	require.Equal(t, 4, len(tc.Names()))

	require.Equal(t,
		[]string{"A", "B", "C", "D"},
		tc.NamesSorted(),
	)
}

func Test_TrafficControl_6(t *testing.T) {
	// Create and CreateOrSetRed.

	tc := NewTrafficControl()

	tc.Create("A")
	require.NotNil(t, tc.Get("A"))

	tc.Get("A").SetGreen()
	tc.CreateOrSetRed("A", "B")

	require.NotNil(t, tc.Get("A"))
	require.NotNil(t, tc.Get("B"))

	require.Equal(t, true, tc.Get("A").IsRed())
	require.Equal(t, true, tc.Get("B").IsRed())
}

func Test_TrafficControl_7(t *testing.T) {
	// Add TrafficLight.

	tc := NewTrafficControl()
	A := NewTrafficLight()

	tc.Add("A", A)
	require.Equal(t, A, tc.Get("A"))
	require.Panics(t, func() {
		tc.Add("A", A)
	})
}

func Test_TrafficControl_8(t *testing.T) {
	// Delete TrafficLight.

	tc := NewTrafficControl("A", "B")

	tc.Delete("A")

	require.Nil(t, tc.Get("A"))
	require.NotNil(t, tc.Get("B"))
}
