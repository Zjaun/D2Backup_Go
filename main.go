package main

import "os"

var (
	subpath = ""
)

func main() {
	if len(os.Args) > 1 {
		subpath = os.Args[1]
	} else {
		subpath = `Saved Games\Diablo II`
	}
	Menu()
}
