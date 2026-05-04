/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

// workerPoolsCmd represents the workerPools command
var workerPoolsCmd = &cobra.Command{
	Use:   "workerPools",
	Short: "https://gobyexample.com/worker-pools",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("workerPools called")
	},
}

func init() {
	rootCmd.AddCommand(workerPoolsCmd)
}

func workerPoolsWorker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Println("worker", id, "started  job", j)
		time.Sleep(time.Second)
		fmt.Println("worker", id, "finished job", j)
		results <- j * 2
	}
}

func main() {

	const numJobs = 5
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	for w := 1; w <= 3; w++ {
		go workerPoolsWorker(w, jobs, results)
	}

	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	for a := 1; a <= numJobs; a++ {
		<-results
	}
}
