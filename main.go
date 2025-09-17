package main

import (
	"flag"
	// "os"
	"strings"
	"sync"

	"github.com/bnea-engineering/reduce-csv-columns/csv"
)

// type options struct {
// 	ExcelOutput *bool
// }

// var Opts *options = &options{}

var excelOutput bool
var outputFilename string
var selectColumns []string

func init() {
	flag.BoolVar(&excelOutput, "excel", false, "outputs multiple files if total rows will exceed excels row limit")
	flag.StringVar(&outputFilename, "out", "result.csv", "set output filename")

	flag.Func("selectColumns", "specify columns to return by name, separated by commas", func(s string) error {
		values := strings.Split(s, ",")
		for _, value := range values {
			selectColumns = append(selectColumns, strings.TrimSpace(value))
		}
		return nil
	})
}

func main() {
	// Get Flags / Args
	// argIndex := permutateArgs(os.Args)
	flag.Parse()

	// filename := os.Args[argIndex]
	filename := flag.Arg(0)
	// println("filename:", filename)
	// println("outputFilename:", outputFilename)
	// println("excelOutput:", excelOutput)
	// println("selectColumns:")
	// for _, column := range selectColumns {
	// 	println(column)
	// }

	// TODO: build as pipeline instead of just a single action. Start reader, pipeline an arguments,
	// if len(selectColumns) > 0 {
	// 	FilterColumns(filename, selectColumns)
	// }

	// Get Rows
	resultChannel, header, err := csv.ReadCSVAsync(filename)
	if err != nil {
		// if err == io.EOF {
		// 	// TODO: handle empty file, or just handle like any other error
		// }
		panic(err)
	}

	// Consume Rows, Get Results
	if len(selectColumns) > 0 {
		var consumerWG sync.WaitGroup
		resultChannel = csv.SelectColumnsAsync(selectColumns, header, resultChannel, &consumerWG)

		// Make a waiter to signal when consumers are finished
		go Waiter(resultChannel, &consumerWG)
	}

	// Write Results
	rowLimit := 0
	if excelOutput {
		rowLimit = 1048576 // Excel row limit is 1,048,576
	}
	// TODO: we should probably pass in the header here to print in each file. Need to account for header in excel row limit or require limit to be greater than 1
	csv.WriteCSVAsync(resultChannel, outputFilename, rowLimit)
}

// Allow flags to be before or after non-flag args
// https://stackoverflow.com/a/25113485
// NOTE: this is very buggy when using arguments like "-out result.csv" among other things, need to fix or ignore
// func permutateArgs(args []string) int {
// 	args = args[1:]
// 	argIndex := 0

// 	for i := range args {
// 		if args[i][0] == '-' {
// 			tmp := args[i]
// 			args[i] = args[argIndex]
// 			args[argIndex] = tmp
// 			argIndex++
// 		}
// 	}

// 	return argIndex + 1
// }

// func FilterColumns(filename string, filterColumns []string) {
// 	// Get Rows
// 	rowChannel, header, err := csv.ReadCSVAsync(filename)
// 	if err != nil {
// 		// if err == io.EOF {
// 		// 	// TODO: handle empty file, or just handle like any other error
// 		// }
// 		panic(err)
// 	}

// 	// Consume Rows, Get Results
// 	var consumerWG sync.WaitGroup
// 	resultChannel := csv.FilterColumnsAsync(filterColumns, header, rowChannel, &consumerWG)

// 	// Make a waiter for consumers to finish
// 	done := make(chan struct{})
// 	go Waiter(done, &consumerWG)

// 	// Write Results
// 	csv.WriteCSVAsync(resultChannel, done)
// }

// TODO: Probably should move this to a separate goroutine helpers library
func Waiter[T any](waitChannel chan T, wg *sync.WaitGroup) {
	wg.Wait()
	close(waitChannel)
}
