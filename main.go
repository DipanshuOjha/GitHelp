package main

import (
	"fmt"
	"os/exec"
)

func main() {
	out, err := exec.Command("git", "branch").Output()

	if err != nil {
		fmt.Println("No git repo is associated with this")
	}
	fmt.Println("the branch exist ", string(out))

}
