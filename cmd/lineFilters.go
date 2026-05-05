/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// lineFiltersCmd represents the lineFilters command
var lineFiltersCmd = &cobra.Command{
	Use:   "lineFilters",
	Short: "https://gobyexample.com/line-filters",
	Run: func(cmd *cobra.Command, args []string) {
		lineFiltersInit()
	},
}

func init() {
	rootCmd.AddCommand(lineFiltersCmd)
}

func lineFiltersInit() {

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {

		ucl := strings.ToUpper(scanner.Text())

		fmt.Println(ucl)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
