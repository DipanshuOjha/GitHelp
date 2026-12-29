package main

import (
	"GitHelp/internal/git"
	"fmt"
	"log"
	"os"
)

func main() {
	branch, err := git.GetGitCurrentBranch()

	if err != nil {
		log.Printf("Something went wrong %v", err)
		os.Exit(1)
	}

	fmt.Printf("%s", branch)

}
