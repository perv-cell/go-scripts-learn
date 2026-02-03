package list

type node struct {
	next *node
	last *node
	val  string
}

func (n *node) Next() bool {
	return n.next != nil
}

func (n *node) Last() bool {
	return n.last != nil
}

func (n *node) Val() string {
	return n.val
}

func (n *node) Set(val string) {
	n.val = val
}

func (n *node) Delet() string {
	n.last.next = n.next
	n.next.last = n.last
	return n.val
}
