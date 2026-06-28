package node

import "fmt"

func Compare(n1 *Node, n2 *Node) bool {
	return fmt.Sprintf("%x", n1.Hash) == fmt.Sprintf("%x", n2.Hash)
}
