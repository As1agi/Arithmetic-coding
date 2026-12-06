package probability

import (
	"bufio"
	"encoding/json"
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
	previousWord := ""
	for scanner.Scan() {
		//fmt.Println(scanner.Text())
		lineWords := strings.Fields(scanner.Text())
		previousWord = loopWords(lineWords, model, previousWord)
	}

	return scanner.Err()
}

// loop through words in the line add update the bigram frequency model
func LoopLine(line []string, model probability) {
	loopWords(line, model, "")
}

func loopWords(words []string, model probability, previousWord string) string {
	for _, word := range words {
		if _, ok := model[word]; !ok {
			model[word] = make(map[string]float64, 1000)
		}
		if previousWord != "" {
			model[previousWord][word] += 1
		}
		previousWord = word
	}
	return previousWord
}
