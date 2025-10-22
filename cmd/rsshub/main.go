package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"rsshub/internal/domain/ports"
)

func main() {
	err := errors.New("the url was not provided")

	urlFlag := flag.String("url", "", "RSS feed URL to parse")
	flag.Parse()

	if *urlFlag == "" {
		fmt.Println(err)
		os.Exit(1)
	}

	resp, err := http.Get(*urlFlag)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	parser := ports.NewXMLParser()
	feed, err := parser.ParseFeed(data)
	fmt.Printf("%+v\n", feed)
}
