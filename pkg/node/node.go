package node

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const numberOfWorkers = 10

type Node struct {
	Name     string
	Hash     []byte
	Children []*Node
	isFile   bool
}

type hashJob struct {
	node *Node
	done chan struct{}
}

func New(rootPath string) (*Node, error) {
	nodeMap := make(map[string]*Node)
	rootNode := Node{Name: "root"}
	nodeMap[filepath.Clean(rootPath)] = &rootNode
	log.Printf("Root path = %s", filepath.Clean(rootPath))

	err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == rootPath {
			return nil
		}

		childNode := Node{
			Name:   path,
			isFile: !d.IsDir(),
		}

		parentPath := filepath.Dir(path)
		parentNode := nodeMap[parentPath]

		parentNode.Children = append(parentNode.Children, &childNode)

		return nil
	})
	if err != nil {
		return nil, err
	}

	semaphoreCh := make(chan struct{}, numberOfWorkers)
	defer close(semaphoreCh)

	// Calculate tree hash
	computeHashForNode(&rootNode, semaphoreCh)

	return &rootNode, nil
}

func computeHashForNode(node *Node, semaphoreCh chan struct{}) {
	// Start go routines for each child
	wg := sync.WaitGroup{}

	for _, child := range node.Children {
		wg.Add(1)

		go func() {
			defer wg.Done()
			computeHashForNode(child, semaphoreCh)
		}()
	}

	wg.Wait()

	computeHash(node, semaphoreCh)
}

func computeHash(node *Node, semChan chan struct{}) {

	semChan <- struct{}{}
	defer func() {
		<-semChan
	}()

	hashFn := sha256.New()
	if node.isFile {
		f, err := os.Open(node.Name)
		if err != nil {
			log.Printf("Unable to read file named %s. %s", node.Name, err)
			return
		}
		defer f.Close()

		_, err = io.Copy(hashFn, f)
		if err != nil {
			log.Printf("Unable to copy file to hash named %s. %s", node.Name, err)
			return
		}
	} else {
		for _, c := range node.Children {
			_, err := hashFn.Write(c.Hash)
			if err != nil {
				log.Printf("Unable to write hash: %s. %s", node.Name, err)
				return
			}
		}
	}

	node.Hash = hashFn.Sum([]byte(node.Name))
	node.Hash = hashFn.Sum([]byte{})

}

func (n *Node) Print() {
	fmt.Printf("%s", n.String(0))
}

func (n *Node) String(level int) string {
	sb := strings.Builder{}
	for range level {
		sb.WriteString("\t")
	}
	sb.WriteString(fmt.Sprintf("%s(%x)\n", n.Name, n.Hash))

	for _, c := range n.Children {
		sb.WriteString(c.String(level + 1))
	}

	return sb.String()
}
