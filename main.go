package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

var page = template.Must(template.New("index.html").Funcs(template.FuncMap{"inc": func(value int) int { return value + 1 }}).ParseFiles(filepath.Join("templates", "index.html")))
var sampleRows []Delivery
var loadMessage string

func main() {
	var err error
	sampleRows, err = loadDeliveries("amazon_delivery.csv", 10)
	if err != nil {
		loadMessage = "CSV belum dapat dibaca: " + err.Error()
		log.Printf("gagal membaca CSV: %v", err)
	} else {
		loadMessage = "Data dimuat dari amazon_delivery.csv"
	}
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/benchmark", benchmarkHandler)
	log.Println("Aplikasi berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metode tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	var data = struct {
		Rows    []Delivery
		Message string
	}{Rows: sampleRows, Message: loadMessage}
	if err := page.Execute(w, data); err != nil {
		log.Printf("gagal merender halaman: %v", err)
	}
}
