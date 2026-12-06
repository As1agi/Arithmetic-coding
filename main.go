package main

import (
	"compressor/compressor"
	"compressor/probability-model"
	"log"
)

func main() {

	probability.CreateProbabilityModel()
	if err := compressor.Compress(
		"input.txt",
		"compressed.wac",
	); err != nil {
		log.Fatalf("error : %s", err)
	}
}
