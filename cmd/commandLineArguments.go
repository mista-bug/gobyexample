/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// commandLineArgumentsCmd represents the commandLineArguments command
var commandLineArgumentsCmd = &cobra.Command{
	Use:   "commandLineArguments",
	Short: "https://gobyexample.com/command-line-arguments",
	Run: func(cmd *cobra.Command, args []string) {
		commandLineArgumentsInit()
	},
}

func init() {
	rootCmd.AddCommand(commandLineArgumentsCmd)
}

func commandLineArgumentsInit() {

	argsWithProg := os.Args
	argsWithoutProg := os.Args[1:]

	arg := os.Args[3]

	fmt.Println(argsWithProg)
	fmt.Println(argsWithoutProg)
	fmt.Println(arg)
}
