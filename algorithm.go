package main

import "time"

type BenchmarkResult struct {
	N            int    `json:"n"`
	Permutations uint64 `json:"permutations"`
	IterativeNS  int64  `json:"iterativeNs"`
	RecursiveNS  int64  `json:"recursiveNs"`
}

func iterativePermutationCount(n int, r int) uint64 {
	var numerator uint64 = 1
	var i int
	for i = 1; i <= n; i++ {
		numerator = numerator * uint64(i)
	}
	var denominator uint64 = 1
	for i = 1; i <= n-r; i++ {
		denominator = denominator * uint64(i)
	}
	return numerator / denominator
}

func recursivePermutationCount(n int, r int) uint64 {
	if r == 0 {
		return 1
	} else {
		return uint64(n) * recursivePermutationCount(n-1, r-1)
	}
}

const benchmarkRepeats = 100000

func measurePartial(n int, r int, algorithm string) BenchmarkResult {
	var result = BenchmarkResult{N: n, IterativeNS: -1, RecursiveNS: -1}
	if algorithm == "iterative" || algorithm == "both" {
		var checksum uint64
		var iteration int
		var started = time.Now()
		for iteration = 0; iteration < benchmarkRepeats; iteration++ {
			checksum = checksum + iterativePermutationCount(n, r)
		}
		result.IterativeNS = time.Since(started).Nanoseconds() / benchmarkRepeats
		result.Permutations = checksum / benchmarkRepeats
	}
	if algorithm == "recursive" || algorithm == "both" {
		var checksum uint64
		var iteration int
		var started = time.Now()
		for iteration = 0; iteration < benchmarkRepeats; iteration++ {
			checksum = checksum + recursivePermutationCount(n, r)
		}
		result.RecursiveNS = time.Since(started).Nanoseconds() / benchmarkRepeats
		if result.Permutations == 0 {
			result.Permutations = checksum / benchmarkRepeats
		}
	}
	return result
}

func measure(n int, algorithm string) BenchmarkResult {
	return measurePartial(n, n, algorithm)
}
