/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"flag"
	"fmt"

	"github.com/spf13/cobra"
)

// commandLineFlagsCmd represents the commandLineFlags command
var commandLineFlagsCmd = &cobra.Command{
	Use:   "commandLineFlags",
	Short: "https://gobyexample.com/command-line-flags",
	Run: func(cmd *cobra.Command, args []string) {
		commandLineFlagsInit()
	},
}

func init() {
	rootCmd.AddCommand(commandLineFlagsCmd)
}

func commandLineFlagsInit() {

	wordPtr := flag.String("word", "foo", "a string")

	numbPtr := flag.Int("numb", 42, "an int")
	forkPtr := flag.Bool("fork", false, "a bool")

	var svar string
	flag.StringVar(&svar, "svar", "bar", "a string var")

	flag.Parse()

	fmt.Println("word:", *wordPtr)
	fmt.Println("numb:", *numbPtr)
	fmt.Println("fork:", *forkPtr)
	fmt.Println("svar:", svar)
	fmt.Println("tail:", flag.Args())
}
