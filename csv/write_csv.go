package csv

import (
	"fmt"
	"strings"

	"encoding/csv"
)

func WriteCSVAsync(resultProducer chan []string, outputFilename string, rowLimit int) {
	filenameSplit := strings.SplitN(outputFilename, ".", 2)
	filenameBase := filenameSplit[0]
	var filenameExtension string
	if len(filenameSplit) > 1 {
		filenameExtension = filenameSplit[1]

	}

	file, err := CreateFile(outputFilename)
	if err != nil {
		panic(err)
	}
	defer CloseFile(file)

	writer := csv.NewWriter(file)
	defer writer.Flush()

	count := 0
	files := 1

ConsumeLoop:
	for {
		select {
		case result, ok := <-resultProducer:
			if !ok {

				break ConsumeLoop
			}

			if err := writer.Write(result); err != nil {
				// TODO: how to handle write errors?
				panic(err)
			}

			count++

			if rowLimit > 0 && count >= rowLimit {
				count = 0
				files++

				writer.Flush()
				CloseFile(file)

				file, err = CreateFile(fmt.Sprintf("%s%d.%s", filenameBase, files, filenameExtension))
				if err != nil {
					panic(err)
				}
				defer CloseFile(file)

				writer = csv.NewWriter(file)
				defer writer.Flush()
			}
		}
	}
}
