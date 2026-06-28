package main

import (
	"fmt"
	"os"
	"sample/pkg/node"
)

func main() {
	folder1 := os.Args[1]
	folder2 := os.Args[2]

	if folder1 == "" || folder2 == "" {
		fmt.Fprintf(os.Stderr, "Two arguments must be supplied with the folders to compare.")
		os.Exit(1)
	}

	nodeOne, err := node.New(folder1)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create node one %s", err)
		os.Exit(1)
	}

	nodeTwo, err := node.New(folder2)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create node two %s", err)
		os.Exit(1)
	}

	fmt.Printf("Node One---")
	nodeOne.Print()

	fmt.Printf("Node Two---")
	nodeTwo.Print()

	fmt.Println(node.Compare(nodeOne, nodeTwo))
}
