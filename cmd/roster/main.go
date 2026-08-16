package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/huwenjie/hwj-go-0226/internal/jsoncli"
	"github.com/huwenjie/hwj-go-0226/internal/roster"
)

func main() {
	minRestText := flag.String("min-rest", roster.DefaultMinRest.String(), "minimum rest between shifts")
	flag.Parse()
	minRest, err := jsoncli.ParseDuration(*minRestText)
	if err != nil || minRest <= 0 {
		fmt.Fprintln(os.Stderr, "invalid -min-rest value")
		os.Exit(2)
	}
	handler := jsoncli.NewHandler(roster.NewService(minRest))
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		if err := encoder.Encode(handler.Handle(scanner.Bytes())); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
