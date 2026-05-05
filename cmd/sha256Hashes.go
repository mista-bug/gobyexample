/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"crypto/sha256"
	"fmt"

	"github.com/spf13/cobra"
)

// sha256HashesCmd represents the sha256Hashes command
var sha256HashesCmd = &cobra.Command{
	Use:   "sha256Hashes",
	Short: "https://gobyexample.com/sha256-hashes",
	Run: func(cmd *cobra.Command, args []string) {
		sha256HashesInit()
	},
}

func init() {
	rootCmd.AddCommand(sha256HashesCmd)
}

func sha256HashesInit() {
	s := "sha256 this string"

	h := sha256.New()

	h.Write([]byte(s))

	bs := h.Sum(nil)

	fmt.Println(s)
	fmt.Printf("%x\n", bs)
}
