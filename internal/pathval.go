package internal

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func PathVal(path string) error {

	if path == ""{
		fmt.Print("Using current directory")
		return nil
	}
	_, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Print("Create path Y/n: ")

			var prompt string
			_, err := fmt.Scanln(&prompt)
			if err != nil {
				fmt.Print("error reading input:", err)
				return err
			}
			prompt = strings.ToLower(strings.TrimSpace(prompt))

			if prompt == "y" || prompt == "" {
				if err := os.MkdirAll(path, 0755); err != nil {
					return err
				}
			}

		} else {
			return err
		}
	}
	return nil
}
