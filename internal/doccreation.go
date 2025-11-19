package internal

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/nguyenthenguyen/docx"
)

func DocCreation(records [][]string, template, path, placeholder string) error {

	err := PathVal(path)
	if err != nil {
		return err
	}

	placeholderArray := strings.Split(placeholder, "")

	for i, record := range records {
	   	if i == 0 {
			continue
		}
		r, err := docx.ReadDocxFile(template)
		if err != nil {
			fmt.Print("Error reading file:", err)
			return err
		}
		defer r.Close()
		doc := r.Editable()
		for j, item := range record {
			currentHeader := placeholderArray[0] + string(records[0][j]) + placeholderArray[1]
			doc.Replace(currentHeader, item, -1)
		}

		filename := fmt.Sprintf("%d.docx", i)

		outputpath := filepath.Join(path, filename)
		err = doc.WriteToFile(outputpath)

		if err != nil {
			fmt.Print("Error reading file:", err)
			return err
		}
	}
	return nil
}
