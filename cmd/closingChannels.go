/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// closingChannelsCmd represents the closingChannels command
var closingChannelsCmd = &cobra.Command{
	Use:   "closingChannels",
	Short: "https://gobyexample.com/closing-channels",
	Run: func(cmd *cobra.Command, args []string) {
		closingChannelsInit()
	},
}

func init() {
	rootCmd.AddCommand(closingChannelsCmd)
}

func closingChannelsInit() {
	jobs := make(chan int, 5)
	done := make(chan bool)

	go func() {
		for {
			j, more := <-jobs
			if more {
				fmt.Println("received job", j)
			} else {
				fmt.Println("received all jobs")
				done <- true
				return
			}
		}
	}()

	for j := 1; j <= 3; j++ {
		jobs <- j
		fmt.Println("sent job", j)
	}
	close(jobs)
	fmt.Println("sent all jobs")

	<-done

	_, ok := <-jobs
	fmt.Println("received more jobs:", ok)
}
