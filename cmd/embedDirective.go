/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"embed"

	"github.com/spf13/cobra"
)

// embedDirectiveCmd represents the embedDirective command
var embedDirectiveCmd = &cobra.Command{
	Use:   "embedDirective",
	Short: "https://gobyexample.com/embed-directive",
	Run: func(cmd *cobra.Command, args []string) {
		embedDirectiveInit()
	},
}

func init() {
	rootCmd.AddCommand(embedDirectiveCmd)
}

//go:embed folder/single_file.txt
var fileString string

//go:embed folder/single_file.txt
var fileByte []byte

//go:embed folder/single_file.txt
//go:embed folder/*.hash
var folder embed.FS

func embedDirectiveInit() {

	print(fileString)
	print(string(fileByte))

	content1, _ := folder.ReadFile("folder/file1.hash")
	print(string(content1))

	content2, _ := folder.ReadFile("folder/file2.hash")
	print(string(content2))
}
