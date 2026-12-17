package trafficlights

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_SignalHead_1(t *testing.T) {
	// Changes between red and green.

	sh := NewSignalHead()
	require.Equal(t, true, sh.IsRed())
	require.Equal(t, false, sh.IsGreen())

	sh.SetGreen()
	require.Equal(t, false, sh.IsRed())
	require.Equal(t, true, sh.IsGreen())

	sh.SetRed()
	require.Equal(t, true, sh.IsRed())
	require.Equal(t, false, sh.IsGreen())
}

func Test_SignalHead_2(t *testing.T) {
	// Waits for green.

	sh := NewSignalHead()

	go func() {
		time.Sleep(10 * time.Millisecond)
		sh.SetGreen()
	}()

	sh.WaitForGreen()

	require.Equal(t, false, sh.IsRed())
	require.Equal(t, true, sh.IsGreen())
}
