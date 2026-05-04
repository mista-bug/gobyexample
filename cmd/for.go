/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// forCmd represents the for command
var forCmd = &cobra.Command{
	Use:   "for",
	Short: "for is Go’s only looping construct. Here are some basic types of for loops.",
	Run: func(cmd *cobra.Command, args []string) {
		forInit()
	},
}

func init() {
	rootCmd.AddCommand(forCmd)
}

func forInit() {

	i := 1
	for i <= 3 {
		fmt.Println("shorthand loop:", i)
		i = i + 1
	}

	for j := 0; j < 3; j++ {
		fmt.Println("standard for loop", j)
	}

	for i := range 3 {
		fmt.Println("range at: ", i)
	}

	for {
		fmt.Println("loop once")
		break
	}

	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println("if %2 == 0 then continue: ", n)
	}
}
