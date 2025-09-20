package main

import (
	"fmt"
	"net/http"
)

type MyHandler struct{}

// // ServeHTTP implements http.Handler.

func (m MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Handler")
}

// funciton to write data
//
//	func writerTo(w io.Writer, message string) {
//		w.Write([]byte(message))
//	}
func main() {
	// file, _ := os.Create("example.txt") //file implements io.writer

	// defer file.Close()

	// // file and os.Stdout both has writer and are polymorphic that is why they can be used to write into files or console
	// writerTo(file, "Hello world")
	// writerTo(os.Stdout, "Hello Console world")

	// to server the http server
	handler := MyHandler{}
	http.ListenAndServe(":8000", handler)
}
