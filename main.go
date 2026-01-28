package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/ilhamrobyana/yventures-test/internal/handler/rest"
	"github.com/ilhamrobyana/yventures-test/internal/usecase/book"
)

func main() {
	port := flag.String("port", "8080", "Server port")
	flag.Parse()

	uc := book.NewBookUsecase()
	handler := rest.NewBookHandler(uc)

	http.HandleFunc("/v1/books/parse", handler.ParseBook)

	addr := ":" + *port
	fmt.Printf("Server starting on http://localhost%s\n", addr)
	fmt.Println("POST /v1/books/parse - Upload ONIX XML file")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
