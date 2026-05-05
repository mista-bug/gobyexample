/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// exitCmd represents the exit command
var exitCmd = &cobra.Command{
	Use:   "exit",
	Short: "https://gobyexample.com/exit",
	Run: func(cmd *cobra.Command, args []string) {
		exitInit()
	},
}

func init() {
	rootCmd.AddCommand(exitCmd)
}

func exitInit() {

	defer fmt.Println("!")

	os.Exit(3)
}
