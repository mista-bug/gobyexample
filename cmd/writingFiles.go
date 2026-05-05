/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// writingFilesCmd represents the writingFiles command
var writingFilesCmd = &cobra.Command{
	Use:   "writingFiles",
	Short: "https://gobyexample.com/writing-files",
	Run: func(cmd *cobra.Command, args []string) {
		writingFilesInit()
	},
}

func init() {
	rootCmd.AddCommand(writingFilesCmd)
}

func checkWritingFiles(e error) {
	if e != nil {
		panic(e)
	}
}

func writingFilesInit() {

	d1 := []byte("hello\ngo\n")
	path1 := filepath.Join(os.TempDir(), "dat1")
	err := os.WriteFile(path1, d1, 0644)
	checkWritingFiles(err)

	path2 := filepath.Join(os.TempDir(), "dat2")
	f, err := os.Create(path2)
	checkWritingFiles(err)

	defer f.Close()

	d2 := []byte{115, 111, 109, 101, 10}
	n2, err := f.Write(d2)
	checkWritingFiles(err)
	fmt.Printf("wrote %d bytes\n", n2)

	n3, err := f.WriteString("writes\n")
	checkWritingFiles(err)
	fmt.Printf("wrote %d bytes\n", n3)

	f.Sync()

	w := bufio.NewWriter(f)
	n4, err := w.WriteString("buffered\n")
	checkWritingFiles(err)
	fmt.Printf("wrote %d bytes\n", n4)

	w.Flush()

}
