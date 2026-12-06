package queue

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_BlockingQueue_Push_Take(t *testing.T) {
	q := NewBlockingQueue[string]()

	q.Push("A")
	q.Push("B")
	q.Push("C")

	expC := &blockingQueueEntry[string]{item: "C", next: nil}
	expB := &blockingQueueEntry[string]{item: "B", next: expC}
	expA := &blockingQueueEntry[string]{item: "A", next: expB}

	require.Equal(t, q.back, expC)
	require.Equal(t, q.front, expA)

	var act string
	var ok bool
	var nilEntry *blockingQueueEntry[string]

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
}

func Test_BlockingQueue_List(t *testing.T) {
	q := NewBlockingQueue[string]()

	q.Push("A")
	q.Push("B")
	q.Push("C")

	act := q.List()
	exp := []string{"A", "B", "C"}
	require.Equal(t, exp, act)
}

func Test_BlockingQueue_Take_async(t *testing.T) {
	q := NewBlockingQueue[string]()

	act := []string{}
	done := make(chan bool)

	go func() {
		for i := 0; i < 3; i++ {
			s, _ := q.Take()
			act = append(act, s)
		}
		close(done)
	}()

	q.Push("A")
	q.Push("B")
	q.Push("C")

	<-done

	exp := []string{"A", "B", "C"}
	require.Equal(t, exp, act)
}

func Test_BlockingQueue_Unblock(t *testing.T) {
	q := NewBlockingQueue[string]()

	q.Unblock()
	_, ok := q.Take()
	require.Equal(t, false, ok)
}
