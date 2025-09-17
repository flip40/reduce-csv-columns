package csv

import (
	"runtime"
	"sync"
)

func SelectColumnsAsync(selectColumns []string, header []string, rowProducer chan []string, waitgroup *sync.WaitGroup) chan []string {
	selectMap := make(map[string]struct{})
	for _, column := range selectColumns {
		selectMap[column] = struct{}{}
	}

	columnPositions := make(map[int]struct{})

	for i, column := range header {
		if _, ok := selectMap[column]; ok {
			columnPositions[i] = struct{}{}
		}
	}

	resultProducer := make(chan []string)

	// TODO: might want to take the number of threads as an argument
	for range runtime.NumCPU() {
		waitgroup.Add(1)
		go selectColumnConsumer(columnPositions, rowProducer, resultProducer, waitgroup)
	}

	return resultProducer
}

func selectColumnConsumer(columnPositions map[int]struct{}, rowProducer chan []string, resultProducer chan []string, waitgroup *sync.WaitGroup) {
ConsumeLoop:
	for {
		select {
		case row, ok := <-rowProducer:
			if !ok {
				break ConsumeLoop
			}

			newRow := []string{}
			for i, value := range row {
				if _, ok := columnPositions[i]; ok {
					newRow = append(newRow, value)
				}
			}

			resultProducer <- newRow
		}
	}

	waitgroup.Done()
}
