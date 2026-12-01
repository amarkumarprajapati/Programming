package lists

import (
	"testing"
)

func TestReverseList(t *testing.T) {
	tail := &Node{Value: 2}
	head := &Node{Value: 1, Next: tail}
	if got := ReverseList(head); got != tail || tail.Next != head || head.Next != nil {
		t.Fatal("incorrect links after reversal")
	}
}
