package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

type SortRequest struct {
	ToSort [][]int `json:"to_sort"`
}

type SortResponse struct {
	SortedArrays [][]int `json:"sorted_arrays"`
	TimeNS       int64   `json:"time_ns"`
}

func sortSequential(toSort [][]int) [][]int {
	sortedArrays := make([][]int, len(toSort))
	for i, arr := range toSort {
		sorted := make([]int, len(arr))
		copy(sorted, arr)
		sort.Ints(sorted)
		sortedArrays[i] = sorted
	}
	return sortedArrays
}

func sortConcurrent(toSort [][]int) [][]int {
	var wg sync.WaitGroup
	wg.Add(len(toSort))

	resultCh := make(chan []int, len(toSort))

	for _, arr := range toSort {
		go func(arr []int) {
			defer wg.Done()
			sorted := make([]int, len(arr))
			copy(sorted, arr)
			sort.Ints(sorted)
			resultCh <- sorted
		}(arr)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	sortedArrays := make([][]int, 0, len(toSort))
	for sorted := range resultCh {
		sortedArrays = append(sortedArrays, sorted)
	}

	return sortedArrays
}

func processSequential(w http.ResponseWriter, r *http.Request) {
	var req SortRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	startTime := time.Now()
	sortedArrays := sortSequential(req.ToSort)
	timeTaken := time.Since(startTime)

	resp := SortResponse{
		SortedArrays: sortedArrays,
		TimeNS:       timeTaken.Nanoseconds(),
	}

	sendJSONResponse(w, resp)
}

func processConcurrent(w http.ResponseWriter, r *http.Request) {
	var req SortRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	startTime := time.Now()
	sortedArrays := sortConcurrent(req.ToSort)
	timeTaken := time.Since(startTime)

	resp := SortResponse{
		SortedArrays: sortedArrays,
		TimeNS:       timeTaken.Nanoseconds(),
	}

	sendJSONResponse(w, resp)
}

func sendJSONResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func main() {
	http.HandleFunc("/process-single", processSequential)
	http.HandleFunc("/process-concurrent", processConcurrent)

	fmt.Println("Server listening on :8000")
	http.ListenAndServe(":8000", nil)
}
