/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// directoriesCmd represents the directories command
var directoriesCmd = &cobra.Command{
	Use:   "directories",
	Short: "https://gobyexample.com/directories",
	Run: func(cmd *cobra.Command, args []string) {
		directoriesInit()
	},
}

func init() {
	rootCmd.AddCommand(directoriesCmd)
}

func checkDirectory(e error) {
	if e != nil {
		panic(e)
	}
}

func directoriesInit() {

	err := os.Mkdir("subdir", 0755)
	checkDirectory(err)

	defer os.RemoveAll("subdir")

	createEmptyFile := func(name string) {
		d := []byte("")
		checkDirectory(os.WriteFile(name, d, 0644))
	}

	createEmptyFile("subdir/file1")

	err = os.MkdirAll("subdir/parent/child", 0755)
	checkDirectory(err)

	createEmptyFile("subdir/parent/file2")
	createEmptyFile("subdir/parent/file3")
	createEmptyFile("subdir/parent/child/file4")

	c, err := os.ReadDir("subdir/parent")
	checkDirectory(err)

	fmt.Println("Listing subdir/parent")
	for _, entry := range c {
		fmt.Println(" ", entry.Name(), entry.IsDir())
	}

	err = os.Chdir("subdir/parent/child")
	checkDirectory(err)

	c, err = os.ReadDir(".")
	checkDirectory(err)

	fmt.Println("Listing subdir/parent/child")
	for _, entry := range c {
		fmt.Println(" ", entry.Name(), entry.IsDir())
	}

	err = os.Chdir("../../..")
	checkDirectory(err)

	fmt.Println("Visiting subdir")
	err = filepath.WalkDir("subdir", visit)
}

func visit(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	fmt.Println(" ", path, d.IsDir())
	return nil
}
