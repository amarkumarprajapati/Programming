package trees

import (
	"slices"
	"testing"
)

func TestInorder(t *testing.T) {
	root := &TreeNode{Value: 2, Left: &TreeNode{Value: 1}, Right: &TreeNode{Value: 3}}
	if got := Inorder(root); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("inorder = %v, want [1 2 3]", got)
	}
	if got := Inorder(nil); len(got) != 0 {
		t.Fatalf("inorder of nil = %v, want empty", got)
	}
}

func TestTrie(t *testing.T) {
	var trie Trie
	trie.Insert("café")
	if !trie.HasPrefix("caf") || trie.HasWord("caf") || trie.HasPrefix("car") {
		t.Fatal("incorrect prefix or word lookup")
	}
	trie.Insert("caf")
	if !trie.HasWord("caf") || !trie.HasWord("café") {
		t.Fatal("inserting a prefix lost a word")
	}
}
