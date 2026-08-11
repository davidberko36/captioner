package main

import (
	"os"
)

func validateVideo(file string) error {
	_, err := os.Stat(file)
	if err != nil {
		return err
	}
	return nil
}

func main() {

}
