/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// recoverCmd represents the recover command
var recoverCmd = &cobra.Command{
	Use:   "recover",
	Short: "https://gobyexample.com/recover",
	Run: func(cmd *cobra.Command, args []string) {
		recoverInit()
	},
}

func init() {
	rootCmd.AddCommand(recoverCmd)
}

// func mayPanic() {
// 	panic("a problem")
// }

func recoverInit() {

	defer func() {
		if r := recover(); r != nil {

			fmt.Println("Recovered. Error:\n", r)
		}
	}()

	// mayPanic()
	panic("a problem")

	fmt.Println("After mayPanic()")
}
