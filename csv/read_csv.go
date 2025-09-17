package csv

import (
	"io"
	"os"

	"encoding/csv"
)

func ReadCSVAsync(filename string) (chan []string, []string, error) {
	file, err := GetFile(filename)
	if err != nil {
		return nil, nil, err
	}

	// reader := csv.NewReader(bufio.NewReader(file))
	csvReader := csv.NewReader(file)

	// TODO: return header row
	header, err := csvReader.Read()
	// if err == io.EOF {
	// 	return nil, nil, nil
	// }
	if err != nil {
		CloseFile(file)
		return nil, nil, err
	}

	rowChannel := make(chan []string)

	go csvRowProducer(file, csvReader, rowChannel)

	return rowChannel, header, nil
}

func csvRowProducer(file *os.File, csvReader *csv.Reader, rowChannel chan []string) {
	defer CloseFile(file)

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// TODO: figure out how to nicely return any errors
			// return nil, err
			println("got error:", err.Error())
			break
		}

		rowChannel <- row
	}

	close(rowChannel)
}
