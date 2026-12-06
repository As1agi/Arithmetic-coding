package compressor

import (
	"bufio"
	"bytes"
	"compressor/probability-model"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

const modelPath string = "model.ndjson"
const totalEntriesPath = "total-entries.txt"

// 1/totalEntries , to partition the space btn 0 and 1 between all unique entries
var initSpace float64

type Interval struct {
	Low  float64
	High float64
}

//we use the total entries to split the probs of every individual token between 0 and 1

func Compress(textPath, outputPath string) error {
	vocabulary, err := probability.LoadVocabulary(modelPath)
	if err != nil {
		return fmt.Errorf("load vocabulary: %w", err)
	}

	data, err := os.ReadFile(textPath)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	// Training-wheels tokenizer.
	tokens := strings.Fields(string(data))

	encoded, err := encodeWords(tokens, vocabulary)
	if err != nil {
		return fmt.Errorf("encode text: %w", err)
	}

	var output bytes.Buffer

	// Simple file header.
	output.WriteString("WAC1")

	// Store token count so the decoder knows how many
	// symbols to reconstruct.
	if err := binary.Write(
		&output,
		binary.BigEndian,
		uint64(len(tokens)),
	); err != nil {
		return err
	}

	output.Write(encoded)

	if err := os.WriteFile(
		outputPath,
		output.Bytes(),
		0644,
	); err != nil {
		return fmt.Errorf("write compressed output: %w", err)
	}

	return nil
}

func createInitialSpaceMap(modelPath string, initialSpace float64) (map[string]Interval, error) {
	if initialSpace <= 0 || initialSpace > 1 {
		return nil, fmt.Errorf("initial space must be greater than 0 and at most 1, got %v", initialSpace)
	}

	modelNDJSON, err := os.Open(modelPath)
	if err != nil {
		return nil, err
	}
	defer modelNDJSON.Close()

	type modelEntry struct {
		Word string `json:"word"`
	}

	decoder := json.NewDecoder(modelNDJSON)
	words := make([]string, 0)
	seen := make(map[string]struct{})
	for {
		var entry modelEntry
		if err := decoder.Decode(&entry); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("decode model JSON: %w", err)
		}
		if entry.Word == "" {
			return nil, fmt.Errorf("model entry has an empty word")
		}
		if _, exists := seen[entry.Word]; exists {
			continue
		}
		seen[entry.Word] = struct{}{}
		words = append(words, entry.Word)
	}

	expectedEntries := int(1 / initialSpace)
	if len(words) != expectedEntries {
		return nil, fmt.Errorf("model contains %d unique words; expected %d from initial space %v", len(words), expectedEntries, initialSpace)
	}

	intervals := make(map[string]Interval, len(words))
	for i, word := range words {
		low := float64(i) * initialSpace
		high := float64(i+1) * initialSpace
		if i == len(words)-1 {
			high = 1
		}
		intervals[word] = Interval{Low: low, High: high}
	}
	return intervals, nil
}

func compressTextFile(initSpace float64) error {
	return nil
}

func getTotalEntries(totalEntriesPath string) (int, error) {
	file, err := os.Open(totalEntriesPath)
	if err != nil {
		return 0, err
	}
	scanner := bufio.NewScanner(file)
	total, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Printf("error converting total entries to int lol %s", err)
		return 0, err
	}
	return total, nil
}

func encodeWords(tokens []string, vocabulary []string) ([]byte, error) {
	total := uint64(len(vocabulary))

	if total > firstQuarter {
		return nil, fmt.Errorf("vocabulary is too large")
	}

	wordIndex := make(map[string]uint64, len(vocabulary))

	for i, word := range vocabulary {
		wordIndex[word] = uint64(i)
	}

	var output bytes.Buffer

	encoder := newArithmeticEncoder(&output)

	for position, word := range tokens {
		index, exists := wordIndex[word]

		if !exists {
			return nil, fmt.Errorf(
				"unknown word %q at token %d",
				word, position,
			)
		}

		// Uniform probability distribution.
		cumLow := index
		cumHigh := index + 1

		if err := encoder.encode(cumLow, cumHigh, total); err != nil {
			return nil, err
		}
	}

	encoder.finish()

	return output.Bytes(), nil
}
