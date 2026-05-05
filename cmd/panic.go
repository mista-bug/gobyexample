/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// panicCmd represents the panic command
var panicCmd = &cobra.Command{
	Use:   "panic",
	Short: "https://gobyexample.com/panic",
	Run: func(cmd *cobra.Command, args []string) {
		panicInit()
	},
}

func init() {
	rootCmd.AddCommand(panicCmd)
}

func panicInit() {

	panic("a problem")

	path := filepath.Join(os.TempDir(), "file")
	_, err := os.Create(path)
	if err != nil {
		panic(err)
	}
}
