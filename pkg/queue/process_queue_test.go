package queue

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ProcessQueue_Push(t *testing.T) {
	act := []string{}

	pq := NewProcessQueue[string](func(s string) {
		act = append(act, strings.ToUpper(s))
	})

	pq.Push("abc")
	pq.Push("xyz")
	pq.Wait()

	exp := []string{
		"ABC",
		"XYZ",
	}
	require.Equal(t, exp, act)
}
