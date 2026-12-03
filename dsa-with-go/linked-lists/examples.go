package lists

type Node struct {
	Value int
	Next  *Node
}

// ReverseList reverses an acyclic list in place.
func ReverseList(head *Node) *Node {
	var previous *Node
	for head != nil {
		next := head.Next
		head.Next = previous
		previous, head = head, next
	}
	return previous
}
