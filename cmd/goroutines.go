/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

// goroutinesCmd represents the goroutines command
var goroutinesCmd = &cobra.Command{
	Use:   "goroutines",
	Short: "A goroutine is a lightweight thread of execution.",
	Run: func(cmd *cobra.Command, args []string) {
		goroutineInit()
	},
}

func init() {
	rootCmd.AddCommand(goroutinesCmd)
}

func someF(from string) {
	for i := range 3 {
		fmt.Println(from, ":", i)
	}
}

func goroutineInit() {

	someF("direct")

	go someF("goroutine")

	go func(msg string) {
		fmt.Println(msg)
	}("going")

	time.Sleep(time.Second)
	fmt.Println("done")
}
