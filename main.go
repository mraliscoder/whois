package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/shlin168/go-whois/whois"
	"github.com/sirupsen/logrus"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a domain")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // Set a context with a timeout
	defer cancel()

	logger := logrus.New()
	logger.SetOutput(io.Discard)

	client, err := whois.NewClient(whois.WithErrLogger(logger)) // Create a new client with default settings
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	queryDomain := os.Args[1]
	whoisDomain, err := client.Query(ctx, queryDomain)
	if err == nil {
		fmt.Println(whoisDomain.RawText)
	} else {
		fmt.Println(err)
	}
}
