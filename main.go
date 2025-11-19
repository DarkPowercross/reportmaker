package main

import (
	"fmt"

	"github.com/Darkpowercross/reportmaker/internal"
)

func main() {

	flags, err := internal.Flagparser()
	if err != nil {
		fmt.Print("Error", err)
		return
	}

	records, err := internal.CSVParse(*flags.CSVpath)
	if err != nil {
		fmt.Print("Error reading file:", err)
		return
	}

	err = internal.DocCreation(records, *flags.Templatedoc, *flags.Outputpath, *flags.Placeholder)

	if err != nil {
		fmt.Print("error:", err)
		return
	}

}
