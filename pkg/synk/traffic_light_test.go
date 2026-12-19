package synk

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_TrafficLight_1(t *testing.T) {
	// Changes between red and green.

	light := NewTrafficLight()
	require.Equal(t, true, light.IsRed())
	require.Equal(t, false, light.IsGreen())

	light.SetGreen()
	require.Equal(t, false, light.IsRed())
	require.Equal(t, true, light.IsGreen())

	light.SetRed()
	require.Equal(t, true, light.IsRed())
	require.Equal(t, false, light.IsGreen())
}

func Test_TrafficLight_2(t *testing.T) {
	// Waits for green.

	light := NewTrafficLight()

	go func() {
		time.Sleep(10 * time.Millisecond)
		light.SetGreen()
	}()

	light.WaitForGreen()

	require.Equal(t, false, light.IsRed())
	require.Equal(t, true, light.IsGreen())
}

func Test_TrafficLight_3(t *testing.T) {
	// Waits for green channel.

	light := NewTrafficLight()

	go func() {
		time.Sleep(10 * time.Millisecond)
		light.SetGreen()
	}()

	<-light.Green()

	require.Equal(t, false, light.IsRed())
	require.Equal(t, true, light.IsGreen())
}
