/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/spf13/cobra"
)

// sortingByFunctionsCmd represents the sortingByFunctions command
var sortingByFunctionsCmd = &cobra.Command{
	Use:   "sortingByFunctions",
	Short: "https://gobyexample.com/sorting-by-functions",
	Run: func(cmd *cobra.Command, args []string) {
		sortingByFunctionsInit()
	},
}

func init() {
	rootCmd.AddCommand(sortingByFunctionsCmd)
}

func sortingByFunctionsInit() {
	fruits := []string{"peach", "banana", "kiwi"}

	lenCmp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}

	slices.SortFunc(fruits, lenCmp)
	fmt.Println(fruits)

	type Person struct {
		name string
		age  int
	}

	people := []Person{
		Person{name: "Jax", age: 37},
		Person{name: "TJ", age: 25},
		Person{name: "Alex", age: 72},
	}

	slices.SortFunc(people,
		func(a, b Person) int {
			return cmp.Compare(a.age, b.age)
		})
	fmt.Println(people)
}
