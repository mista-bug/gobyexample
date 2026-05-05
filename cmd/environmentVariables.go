/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// environmentVariablesCmd represents the environmentVariables command
var environmentVariablesCmd = &cobra.Command{
	Use:   "environmentVariables",
	Short: "https://gobyexample.com/environment-variables",
	Run: func(cmd *cobra.Command, args []string) {
		environmentVariablesInit()
	},
}

func init() {
	rootCmd.AddCommand(environmentVariablesCmd)
}

func environmentVariablesInit() {

	os.Setenv("FOO", "1")
	fmt.Println("FOO:", os.Getenv("FOO"))
	fmt.Println("BAR:", os.Getenv("BAR"))

	fmt.Println()
	for _, e := range os.Environ() {
		pair := strings.SplitN(e, "=", 2)
		fmt.Println(pair[0])
	}
}
