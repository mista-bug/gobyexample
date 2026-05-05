/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

// testingAndBenchmarkingCmd represents the testingAndBenchmarking command
var testingAndBenchmarkingCmd = &cobra.Command{
	Use:   "testingAndBenchmarking",
	Short: "https://gobyexample.com/testing-and-benchmarking",
	Run: func(cmd *cobra.Command, args []string) {
		// exeCmd := exec.Command("go", "test", "-v")
		exeCmd := exec.Command("go", "test", "-v", "./tests")
		output, err := exeCmd.CombinedOutput()
		if err != nil {
			fmt.Println("Error:", err)
		}

		fmt.Println(string(output))
	},
}

func init() {
	rootCmd.AddCommand(testingAndBenchmarkingCmd)
}
