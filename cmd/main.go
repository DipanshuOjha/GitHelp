package main

import (
	"GitHelp/internal/git"
	"fmt"
)

func main() {
	branch, err := git.GetGitCurrentBranch()

	if err != nil {
		fmt.Println("Some fucked up")
	}

	fmt.Println("here is the branch ", branch)

}
