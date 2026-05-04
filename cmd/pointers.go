/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// pointersCmd represents the pointers command
var pointersCmd = &cobra.Command{
	Use:   "pointers",
	Short: "Go supports pointers, allowing you to pass references to values and records within your program.",
	Run: func(cmd *cobra.Command, args []string) {
		pointersInit()
	},
}

func init() {
	rootCmd.AddCommand(pointersCmd)
}

func zeroval(ival int) {
	ival = 0
}

func zeroptr(iptr *int) {
	*iptr = 0
}

func pointersInit() {
	i := 1
	fmt.Println("initial:", i)

	zeroval(i)
	fmt.Println("zeroval:", i)

	zeroptr(&i)
	fmt.Println("zeroptr:", i)

	fmt.Println("pointer:", &i)
}
