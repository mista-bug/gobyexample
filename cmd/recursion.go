/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// recursionCmd represents the recursion command
var recursionCmd = &cobra.Command{
	Use:   "recursion",
	Short: "Go supports recursive functions. Here’s a classic example",
	Run: func(cmd *cobra.Command, args []string) {
		recursionInit()
	},
}

func init() {
	rootCmd.AddCommand(recursionCmd)
}

func fact(n int) int {
	if n == 0 {
		return 1
	}
	return n * fact(n-1)
}

func recursionInit() {
	fmt.Println(fact(7))

	var fib func(n int) int

	fib = func(n int) int {
		if n < 2 {
			return n
		}

		return fib(n-1) + fib(n-2)
	}

	fmt.Println(fib(7))
}
