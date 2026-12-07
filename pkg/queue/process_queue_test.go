package queue

import (
	"strings"
	"testing"
	"time"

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

func Test_ProcessQueue_Await_1(t *testing.T) {
	var before time.Time
	var after time.Time

	q := NewProcessQueue[string](func(s string) {
		time.Sleep(35 * time.Millisecond)
	})

	before = time.Now()
	q.Await("A", "B", "C")
	after = time.Now()

	// q.Await should take over 100ms before it resumes.
	// We add 100ms to the before time and it should still
	// be less than the after time.

	hundredMS, _ := time.ParseDuration("100ms")
	stillBefore := before.Add(hundredMS)
	require.Equal(t, true, stillBefore.Before(after))
}
