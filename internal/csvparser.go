package internal

import (
	"encoding/csv"
	"fmt"
	"os"
)

func CSVParse(file string) ([][]string, error) {
	fmt.Println("Reading csv file")
	content, err := os.Open(file)
	if err != nil {
		fmt.Print("Error reading file:", err)
		return nil, err
	}
	defer content.Close()

	csvreader := csv.NewReader(content)
	records, err := csvreader.ReadAll()
	if err != nil {
		fmt.Print("Error parsing csv content:", err)
		return nil, err
	}

	fmt.Print("successfully read CSV file")

	return records, nil
}
