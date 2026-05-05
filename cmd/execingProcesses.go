/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"
	"os/exec"
	"syscall"

	"github.com/spf13/cobra"
)

// execingProcessesCmd represents the execingProcesses command
var execingProcessesCmd = &cobra.Command{
	Use:   "execingProcesses",
	Short: "https://gobyexample.com/execing-processes",
	Run: func(cmd *cobra.Command, args []string) {
		execingProcessesInit()
	},
}

func init() {
	rootCmd.AddCommand(execingProcessesCmd)
}

func execingProcessesInit() {

	binary, lookErr := exec.LookPath("ls")
	if lookErr != nil {
		panic(lookErr)
	}

	args := []string{"ls", "-a", "-l", "-h"}

	env := os.Environ()

	execErr := syscall.Exec(binary, args, env)
	if execErr != nil {
		panic(execErr)
	}
}
