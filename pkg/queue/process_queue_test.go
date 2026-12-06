package queue

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ProcessQueue_Push(t *testing.T) {
	act := []string{}

	q := NewProcessQueue[string](func(s string) {
		act = append(act, strings.ToUpper(s))
	})

	q.Push("abc")
	q.Push("xyz")
	q.Wait()

	exp := []string{"ABC", "XYZ"}
	require.Equal(t, exp, act)
}

func Test_ProcessQueue_List(t *testing.T) {
	q := NewProcessQueue[string](func(s string) {
		// Meh
	})

	q.Halt()

	q.Push("A")
	q.Push("B")
	q.Push("C")

	exp := []string{"A", "B", "C"}
	require.Equal(t, exp, q.List())
}

func Test_UpdateProcessor(t *testing.T) {
	act := []string{}

	q := NewProcessQueue[string](func(s string) {
		act = append(act, strings.ToUpper(s))
	})

	q.Push("abc")
	q.Wait()

	q = UpdateProcessor(q, func(s string) {
		act = append(act, strings.ToLower(s))
	})

	q.Push("XYZ")
	q.Wait()

	exp := []string{"ABC", "xyz"}
	require.Equal(t, exp, act)
}
