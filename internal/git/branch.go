package git

import (
	"os/exec"
)

func GetGitCurrentBranch() (string, error) {
	out, err := exec.Command("git", "branch", "--show-current").Output()

	if err != nil {
		return "", err
	}

	return string(out), nil
}
