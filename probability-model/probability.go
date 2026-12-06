package probability

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// word -- word preceding -- frequency
// we store the data in the map in memory then write it to disk as ndjson

type probability map[string]map[string]float64

func CreateProbabilityModel() {
	dirPath := "./probability-model/text" // Change this to your directory path
	totalEntriesPath := "total-entries.txt"
	model := probability{}
	var uniqueEntries int

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatal(err)
	}

	loopFileEntries(entries, dirPath, model, &uniqueEntries)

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

	// totalEntries := len(model)
	if file, err := os.Create(totalEntriesPath); err != nil {
		_ = fmt.Errorf("error creating total Entries files %v", err)
		file.Close()
	} else {
		file.WriteString(fmt.Sprintf("%v", uniqueEntries))
		file.Close()
	}

}

func loopFileEntries(entries []os.DirEntry, dirPath string, model probability, unique *int) {
	for _, entry := range entries {
		// Skip subdirectories
		if entry.IsDir() {
			continue
		}
		fullPath := filepath.Join(dirPath, entry.Name())
		if err := readFileLines(fullPath, model, unique); err != nil {
			log.Printf("error reading %s: %v", fullPath, err)
		}
	}
}

func readFileLines(path string, model probability, unique *int) error {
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
		previousWord = loopWords(lineWords, model, previousWord, unique)
	}

	return scanner.Err()
}

// loop through words in the line add update the bigram frequency model
func LoopLine(line []string, model probability, unique *int) {
	loopWords(line, model, "", unique)
}

func loopWords(words []string, model probability, previousWord string, unique *int) string {
	for _, word := range words {
		if _, ok := model[word]; !ok {
			model[word] = make(map[string]float64, 1000)
			(*unique)++
		}
		if previousWord != "" {
			model[previousWord][word] += 1
		}
		previousWord = word
	}
	return previousWord
}

func LoadVocabulary(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	type modelEntry struct {
		Word string `json:"word"`
	}

	decoder := json.NewDecoder(file)

	seen := make(map[string]struct{})
	words := make([]string, 0)

	for {
		var entry modelEntry

		err := decoder.Decode(&entry)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode vocabulary: %w", err)
		}

		if entry.Word == "" {
			return nil, fmt.Errorf("empty vocabulary entry")
		}

		if _, exists := seen[entry.Word]; exists {
			continue
		}

		seen[entry.Word] = struct{}{}
		words = append(words, entry.Word)
	}

	if len(words) == 0 {
		return nil, fmt.Errorf("empty vocabulary")
	}

	sort.Strings(words)

	return words, nil
}
