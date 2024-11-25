package utils

import (
	"fmt"
	"strings"

	"github.com/manifoldco/promptui"
)

func GetUserInput(promptLabel string) (string, error) {
	prompt := promptui.Prompt{
		Label: promptLabel,
	}
	return prompt.Run()
}

func ParseArgs(args string, expectedCount int) ([]string, error) {
	parsedArgs := strings.Fields(args)
	if len(parsedArgs) < expectedCount {
		return nil, fmt.Errorf("insufficient arguments provided")
	} else if len(parsedArgs) > expectedCount {
		return nil, fmt.Errorf("too many arguments provided")
	}
	return parsedArgs, nil
}
