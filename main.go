package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	rs, err := http.Get("https://checkip.amazonaws.com")
	if err != nil {
		log.Fatal(err)
	}

	content, err := io.ReadAll(rs.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print("public ip (per checkip.amazonaws.com): ")
	fmt.Println(string(content))
}
