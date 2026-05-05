/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

// channelSynchronizationCmd represents the channelSynchronization command
var channelSynchronizationCmd = &cobra.Command{
	Use:   "channelSynchronization",
	Short: "https://gobyexample.com/channel-synchronization",
	Run: func(cmd *cobra.Command, args []string) {
		channelSynchronizationInit()
	},
}

func init() {
	rootCmd.AddCommand(channelSynchronizationCmd)
}

func worker(done chan bool) {
	fmt.Print("working...")
	time.Sleep(time.Second)
	fmt.Println("done")
	done <- true
}

func channelSynchronizationInit() {

	done := make(chan bool, 1)
	go worker(done)

	<-done
}
