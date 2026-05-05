/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// variadicFunctionsCmd represents the variadicFunctions command
var variadicFunctionsCmd = &cobra.Command{
	Use:   "variadicFunctions",
	Short: "https://gobyexample.com/variadic-functions",
	Run: func(cmd *cobra.Command, args []string) {
		variadicFunctionsInit()
	},
}

func init() {
	rootCmd.AddCommand(variadicFunctionsCmd)
}

func sum(nums ...int) {
	fmt.Print(nums, " ")
	total := 0

	for _, num := range nums {
		total += num
	}
	fmt.Println(total)
}

func variadicFunctionsInit() {

	sum(1, 2)
	sum(1, 2, 3)

	nums := []int{1, 2, 3, 4}
	sum(nums...)
}
