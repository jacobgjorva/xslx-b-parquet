package main

import (
	"fmt"
	"os"

	"github.com/xuri/excelize/v2"
)


func main() {

	if len(os.Args) < 2 {
		os.Exit(1)
	}

	path := os.Args[1]

	f, err := excelize.OpenFile(path)
	if err != nil {
		panic(err)
	}

 	sheets := f.GetSheetList()
	fmt.Println(sheets)


	for _, s := range sheets {
		fmt.Println(" --", s)
	}

	if len(sheets) == 0 {
		fmt.Println("No sheet found")
		return
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		panic(err)
	}

	fmt.Println("Printing first 5 rows")
	for i, r := range rows {
		if i >= 5 {
			break
		}
		fmt.Println(r)
	}
}

