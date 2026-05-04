/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// multipleReturnValuesCmd represents the multipleReturnValues command
var multipleReturnValuesCmd = &cobra.Command{
	Use:   "multipleReturnValues",
	Short: "Go has built-in support for multiple return values. This feature is used often in idiomatic Go, for example to return both result and error values from a function.",
	Run: func(cmd *cobra.Command, args []string) {
		multipleReturnValuesInit()
	},
}

func init() {
	rootCmd.AddCommand(multipleReturnValuesCmd)
}

func vals() (int, int) {
	return 3, 7
}

func multipleReturnValuesInit() {

	a, b := vals()
	fmt.Println(a)
	fmt.Println(b)

	_, c := vals()
	fmt.Println(c)
}
