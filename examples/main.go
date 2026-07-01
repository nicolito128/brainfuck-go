package main

import (
	"flag"
	"log"

	"github.com/nicolito/brainfuck-go"
)

var (
	sizeFlag = flag.Int("s", 30000, "Size for the line of bytes (state)")
	fileFlag = flag.String("f", "", "Program file to execute")
)

func main() {
	flag.Parse()

	size := *sizeFlag
	file := *fileFlag

	bf := brainfuck.New(size, nil, nil)

	err := bf.ExecFile(file)
	if err != nil {
		log.Fatalf("Error trying to run the program: %v", err)
	}
}
