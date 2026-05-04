/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"math"

	"github.com/spf13/cobra"
)

// constantsCmd represents the constants command
const s string = "constant"

var constantsCmd = &cobra.Command{
	Use:   "constants",
	Short: "Go supports constants of character, string, boolean, and numeric values.",
	Run: func(cmd *cobra.Command, args []string) {
		constants()
	},
}

func init() {
	rootCmd.AddCommand(constantsCmd)
}

func constants() {
	fmt.Println(s)
	const n = 500000000
	const d = 3e20 / n
	fmt.Println(d)
	fmt.Println(int64(d))
	fmt.Println(math.Sin(n))
}
