package probability

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// word -- word preceding -- frequency
// we store the data in the map in memory then write it to disk as ndjson

type probability map[string]map[string]float64

func CreateProbabilityModel() {
	dirPath := "./probability-model/text" // Change this to your directory path
	model := probability{}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatal(err)
	}
	loopFileEntries(entries, dirPath, model)

	//we dump the probabilities as a ndjson file
	ndjson, err := os.Create("model.ndjson")
	if err != nil {
		log.Fatalf("Error creating .ndjson file %v", err)
	}
	defer ndjson.Close()

	encoder := json.NewEncoder(ndjson)
	for word, frequencies := range model {
		if err := encoder.Encode(map[string]any{
			"word":        word,
			"frequencies": frequencies,
		}); err != nil {
			log.Printf("error encoding %q: %v", word, err)
		}
	}
}

func loopFileEntries(entries []os.DirEntry, dirPath string, model probability) {
	for _, entry := range entries {
		// Skip subdirectories
		if entry.IsDir() {
			continue
		}
		fullPath := filepath.Join(dirPath, entry.Name())
		if err := readFileLines(fullPath, model); err != nil {
			log.Printf("error reading %s: %v", fullPath, err)
		}
	}
}

func readFileLines(path string, model probability) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	// Put file opening in a separate function so defer closes each file
	// immediately after reading, rather than keeping all files open until main() exits.
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
		lineStrings := strings.Split(scanner.Text(), " ")
		LoopLine(lineStrings, model)
	}

	return scanner.Err()
}

// loop through words in the line add update the bigram frequency model
func LoopLine(line []string, model probability) {
	//loop through strings in the line and add them to the model
	len := len(line)
	var nextString string
	for curr, word := range line {
		if curr+1 < len {
			nextString = line[curr+1]
		} else {
			nextString = ""
		}

		if _, ok := model[word]; !ok {
			//add value to the map
			model[word] = make(map[string]float64, 1000)
		}
		//add the next word to the map and increase the frequency by one
		//check if next string is not empty or EOF/EOL
		if nextString != "" {
			model[word][nextString] += 1
		}

	}
}
