package main

import (
	"bufio"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v2"
)

const (
	marker = "# insertRolesHere"
)

func main() {

	if len(os.Args) != 3 {
		panic("from and to file needed as args")
	}
	fromFileName := os.Args[1]
	toFileName := os.Args[2]

	from, err := os.ReadFile(fromFileName) // #nosec G304
	if err != nil {
		log.Fatal(err)
	}
	fromObject := make(map[string]interface{})
	if err := yaml.Unmarshal(from, fromObject); err != nil {
		log.Fatal(err)
	}

	toFile, err := os.Open(toFileName) // #nosec G304
	if err != nil {
		log.Fatal(err)
	}

	oldToContent := ""
	toContent := ""
	scanner := bufio.NewScanner(toFile)
	pastMarker := false
	for scanner.Scan() {
		line := scanner.Text() + "\n"
		oldToContent += line
		if !pastMarker {
			toContent += line
		}
		pastMarker = pastMarker || strings.HasPrefix(line, marker)

	}
	_ = toFile.Close()

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	toObject := map[string]interface{}{
		"rules": fromObject["rules"],
	}
	toOut, err := yaml.Marshal(toObject)
	if err != nil {
		log.Fatal(err)
	}
	toContent += string(toOut)

	if oldToContent == toContent {
		log.Printf("roles %s not changed", toFileName)
	} else {
		if err := os.WriteFile(toFileName, []byte(toContent), 0600); err != nil {
			log.Fatal(err)
		}
		log.Printf("roles %s updated", toFileName)
	}
}
