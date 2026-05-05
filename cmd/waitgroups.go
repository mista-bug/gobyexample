/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

// waitgroupsCmd represents the waitgroups command
var waitgroupsCmd = &cobra.Command{
	Use:   "waitgroups",
	Short: "https://gobyexample.com/waitgroups",
	Run: func(cmd *cobra.Command, args []string) {
		waitgroupsInit()
	},
}

func init() {
	rootCmd.AddCommand(waitgroupsCmd)
}

func waitgroupsInit() {

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Go(func() {
			waitgroupsWorker(i)
		})
	}

	wg.Wait()
}

func waitgroupsWorker(id int) {
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Millisecond * 500)
	fmt.Printf("Worker %d done\n", id)
}
