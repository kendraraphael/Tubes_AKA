package main

import (
	"encoding/json"
	"net/http"
)

type BenchmarkResponse struct {
	Algorithm string            `json:"algorithm"`
	Results   []BenchmarkResult `json:"results"`
	Error     string            `json:"error,omitempty"`
}

func benchmarkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Gunakan POST", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		N         string `json:"n"`
		R         string `json:"r"`
		Algorithm string `json:"algorithm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Error: "Input JSON tidak valid"})
		return
	}
	n, err := parseInputNumber(request.N)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Error: err.Error()})
		return
	}
	rLength, err := parseInputNumber(request.R)
	if err != nil || rLength > n {
		writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Error: "r harus bilangan bulat dari 1 sampai n"})
		return
	}
	if request.Algorithm != "iterative" && request.Algorithm != "recursive" && request.Algorithm != "both" {
		writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Error: "Pilihan algoritma tidak valid"})
		return
	}
	var results = make([]BenchmarkResult, 0, n)
	var size int
	for size = 1; size <= n; size++ {
		var effectiveR = rLength
		if effectiveR > size {
			effectiveR = size
		}
		var row = measurePartial(size, effectiveR, request.Algorithm)
		results = append(results, row)
	}
	writeJSON(w, http.StatusOK, BenchmarkResponse{Algorithm: request.Algorithm, Results: results})
}

func writeJSON(w http.ResponseWriter, status int, value BenchmarkResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	var encoder = json.NewEncoder(w)
	if err := encoder.Encode(value); err != nil {
		return
	}
}
