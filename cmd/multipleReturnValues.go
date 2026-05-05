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
	Short: "https://gobyexample.com/multiple-return-values",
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
