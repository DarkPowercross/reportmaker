package internal

import (
	"flag"
	"fmt"
)

type flags struct {
	CSVpath     *string
	Templatedoc *string
	Outputpath  *string
	Placeholder *string
}

func Flagparser() (flags, error) {
	f := flags{
		Outputpath:  flag.String("output", "", "path to output"),
		Templatedoc: flag.String("templatedoc", "", "path to doc file"),
		CSVpath:     flag.String("csv", "", "path to csv file"),
		Placeholder: flag.String("placeholder", "[]", "define the placholder in the template. Default will be <>."),
	}

	flag.Parse()

	required := map[string]*string{
		"-templatedoc": f.Templatedoc,
		"-csv":         f.CSVpath,
	}

	for name, val := range required {
		if val == nil || *val == "" {
			return f, fmt.Errorf("missing required flag %s", name)
		}
	}

	if (flags{}) == f {
		return flags{}, fmt.Errorf("please define your query. Use reportmaker -help")
	}

	return f, nil

}
