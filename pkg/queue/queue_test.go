package queue

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Queue_Push_Take(t *testing.T) {
	q := Queue[string]{}

	q.Push("A")
	q.Push("B")
	q.Push("C")

	expC := &queueEntry[string]{item: "C", next: nil}
	expB := &queueEntry[string]{item: "B", next: expC}
	expA := &queueEntry[string]{item: "A", next: expB}

	require.Equal(t, q.back, expC)
	require.Equal(t, q.front, expA)

	var act string
	var ok bool
	var nilEntry *queueEntry[string]

	act, ok = q.Take()
	require.Equal(t, true, ok)
	require.Equal(t, "A", act)
	require.Equal(t, expC, q.back)
	require.Equal(t, expB, q.front)

	act, ok = q.Take()
	require.Equal(t, true, ok)
	require.Equal(t, "B", act)
	require.Equal(t, expC, q.back)
	require.Equal(t, expC, q.front)

	act, ok = q.Take()
	require.Equal(t, true, ok)
	require.Equal(t, "C", act)
	require.Equal(t, nilEntry, q.back)
	require.Equal(t, nilEntry, q.front)

	act, ok = q.Take()
	require.Equal(t, false, ok)
	require.Equal(t, "", act)
}

func Test_Queue_List(t *testing.T) {
	q := Queue[string]{}

	q.Push("A")
	q.Push("B")
	q.Push("C")

	act := q.List()
	exp := []string{"A", "B", "C"}
	require.Equal(t, exp, act)
}
