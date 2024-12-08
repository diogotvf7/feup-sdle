package view

import (
	"fmt"
)

type CLIView struct{}

func NewCLIView() (*CLIView, error) {
	return &CLIView{}, nil
}

func (v *CLIView) DisplayMessage(msg string) {
	fmt.Println(msg)
}

func (v *CLIView) DisplayError(err error) {
	fmt.Printf("Error: %s\n", err.Error())
}

func (v *CLIView) DisplayHelp(commands map[string]string) {
	fmt.Println("Available commands:")
	for cmd, desc := range commands {
		fmt.Printf("%s: %s\n", cmd, desc)
	}
}
