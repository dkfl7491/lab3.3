package ds

type fullNode struct {
	value       string
	left, right *fullNode
}
type FullBinaryTree struct {
	root  *fullNode
	order []string
}

func (t *FullBinaryTree) Insert(v string) {
	n := &fullNode{value: v}
	t.order = append(t.order, v)
	if t.root == nil {
		t.root = n
		return
	}
	q := []*fullNode{t.root}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if p.left == nil {
			p.left = n
			return
		}
		if p.right == nil {
			p.right = n
			return
		}
		q = append(q, p.left, p.right)
	}
}
func containsFull(n *fullNode, v string) bool {
	return n != nil && (n.value == v || containsFull(n.left, v) || containsFull(n.right, v))
}
func (t *FullBinaryTree) Contains(v string) bool { return containsFull(t.root, v) }
func full(n *fullNode) bool {
	if n == nil {
		return true
	}
	return (n.left == nil) == (n.right == nil) && full(n.left) && full(n.right)
}
func (t *FullBinaryTree) IsFull() bool     { return full(t.root) }
func (t *FullBinaryTree) Values() []string { return append([]string(nil), t.order...) }
