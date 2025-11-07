package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	conn "rsshub/internal/adapters/outbound"
	"rsshub/internal/application/ports"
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
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	parser := ports.NewXMLParser()
	feed, err := parser.ParseFeed(data)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	articles, _ := parser.ParseArticles(feed)
	fmt.Printf("%+v\n", articles)
	fmt.Printf("%+v\n", feed)

	//sql connection
	db, err := conn.ConnectPostgres()
	if err != nil {
		log.Fatalf("Couldn't connect to the database: %v", err)
		return
	}
	fmt.Println("Successfully Connected!")
	defer db.Close()
}
