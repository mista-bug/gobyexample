/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// methodsCmd represents the methods command
var methodsCmd = &cobra.Command{
	Use:   "methods",
	Short: "Go supports methods defined on struct types.",
	Run: func(cmd *cobra.Command, args []string) {
		methodsInit()
	},
}

func init() {
	rootCmd.AddCommand(methodsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// methodsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// methodsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

type rectInt struct {
	width, height int
}

func (r *rectInt) area() int {
	return r.width * r.height
}

func (r rectInt) perim() int {
	return 2*r.width + 2*r.height
}

func methodsInit() {
	r := rectInt{width: 10, height: 5}

	fmt.Println("area: ", r.area())
	fmt.Println("perim:", r.perim())

	rp := &r
	fmt.Println("area: ", rp.area())
	fmt.Println("perim:", rp.perim())
}
