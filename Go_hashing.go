package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
)

type PatientJob struct {
	Index int
	ID    string
}

type PatientResult struct {
	Index    int
	HashedID string
}

func hashPatient(id string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id))
	return hex.EncodeToString(mac.Sum(nil))
}

func worker(
	workerID int,
	jobs <-chan PatientJob,
	results chan<- PatientResult,
	key []byte,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	for job := range jobs {
		fmt.Println("worker", workerID, "Hashing patient ID:", job.ID)
		hashedID := hashPatient(job.ID, key)
		results <- PatientResult{Index: job.Index, HashedID: hashedID}
	}
}

func main() {
	patients := []string{"patient1", "patient2", "patient3", "patient4", "patient5"}
	key := []byte("secret-key")

	jobs := make(chan PatientJob, 2)
	results := make(chan PatientResult, 2)
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(i, jobs, results, key, &wg)
	}

	go func() {
		for index, patient := range patients {
			jobs <- PatientJob{Index: index, ID: patient}
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	output := make([]string, len(patients))
	for result := range results {
		output[result.Index] = result.HashedID
	}

	for index, hashed := range output {
		fmt.Println(index, hashed)
	}
}
