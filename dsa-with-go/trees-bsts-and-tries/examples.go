package trees

type TreeNode struct {
	Value       int
	Left, Right *TreeNode
}

// Inorder visits the left subtree, root, and right subtree.
func Inorder(root *TreeNode) []int {
	values := []int{}
	var visit func(*TreeNode)
	visit = func(node *TreeNode) {
		if node == nil {
			return
		}
		visit(node.Left)
		values = append(values, node.Value)
		visit(node.Right)
	}
	visit(root)
	return values
}

// Trie stores words and prefixes by Unicode code point. Its zero value is ready to use.
type Trie struct {
	children map[rune]*Trie
	word     bool
}

func (t *Trie) Insert(word string) {
	node := t
	for _, char := range word {
		if node.children == nil {
			node.children = make(map[rune]*Trie)
		}
		if node.children[char] == nil {
			node.children[char] = &Trie{}
		}
		node = node.children[char]
	}
	node.word = true
}

func (t *Trie) HasWord(word string) bool {
	node := t.find(word)
	return node != nil && node.word
}

func (t *Trie) HasPrefix(prefix string) bool {
	return t.find(prefix) != nil
}

func (t *Trie) find(prefix string) *Trie {
	node := t
	for _, char := range prefix {
		node = node.children[char]
		if node == nil {
			return nil
		}
	}
	return node
}
