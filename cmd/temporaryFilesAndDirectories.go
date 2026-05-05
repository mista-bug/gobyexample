/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// temporaryFilesAndDirectoriesCmd represents the temporaryFilesAndDirectories command
var temporaryFilesAndDirectoriesCmd = &cobra.Command{
	Use:   "temporaryFilesAndDirectories",
	Short: "https://gobyexample.com/temporary-files-and-directories",
	Run: func(cmd *cobra.Command, args []string) {
		temporaryFilesAndDirectoriesInit()
	},
}

func init() {
	rootCmd.AddCommand(temporaryFilesAndDirectoriesCmd)
}

func temporaryFilesAndDirectoriesInit() {

	f, err := os.CreateTemp("", "sample")
	if err != nil {
		panic(err)
	}

	fmt.Println("Temp file name:", f.Name())

	defer os.Remove(f.Name())

	_, err = f.Write([]byte{1, 2, 3, 4})
	if err != nil {
		panic(err)
	}

	dname, err := os.MkdirTemp("", "sampledir")
	if err != nil {
		panic(err)
	}
	fmt.Println("Temp dir name:", dname)

	defer os.RemoveAll(dname)

	fname := filepath.Join(dname, "file1")
	err = os.WriteFile(fname, []byte{1, 2}, 0666)
	if err != nil {
		panic(err)
	}
}
