/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"
)

// sortingCmd represents the sorting command
var sortingCmd = &cobra.Command{
	Use:   "sorting",
	Short: "https://gobyexample.com/sorting",
	Run: func(cmd *cobra.Command, args []string) {
		sortingInit()
	},
}

func init() {
	rootCmd.AddCommand(sortingCmd)
}

func sortingInit() {

	strs := []string{"c", "a", "b"}
	slices.Sort(strs)
	fmt.Println("Strings:", strs)

	ints := []int{7, 2, 4}
	slices.Sort(ints)
	fmt.Println("Ints:   ", ints)

	s := slices.IsSorted(ints)
	fmt.Println("Sorted: ", s)
}
