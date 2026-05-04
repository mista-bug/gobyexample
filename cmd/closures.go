/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// closuresCmd represents the closures command
var closuresCmd = &cobra.Command{
	Use:   "closures",
	Short: "Go supports anonymous functions, which can form closures. Anonymous functions are useful when you want to define a function inline without having to name it.",
	Run: func(cmd *cobra.Command, args []string) {
		closuresInit()
	},
}

func init() {
	rootCmd.AddCommand(closuresCmd)
}

func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func closuresInit() {

	nextInt := intSeq()

	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())

	newInts := intSeq()
	fmt.Println(newInts())
}
