/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/spf13/cobra"
)

// atomicCountersCmd represents the atomicCounters command
var atomicCountersCmd = &cobra.Command{
	Use:   "atomicCounters",
	Short: "https://gobyexample.com/atomic-counters",
	Run: func(cmd *cobra.Command, args []string) {
		// fmt.Println("atomicCounters called")
		atomicCountersInit()
	},
}

func init() {
	rootCmd.AddCommand(atomicCountersCmd)
}

func atomicCountersInit() {

	var ops atomic.Uint64

	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			for range 1000 {

				ops.Add(1)
			}
		})
	}

	wg.Wait()

	fmt.Println("ops:", ops.Load())
}
