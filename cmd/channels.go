/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// channelsCmd represents the channels command
var channelsCmd = &cobra.Command{
	Use:   "channels",
	Short: "https://gobyexample.com/channels",
	Run: func(cmd *cobra.Command, args []string) {
		channelsInit()
	},
}

func init() {
	rootCmd.AddCommand(channelsCmd)
}

func channelsInit() {

	messages := make(chan string)

	go func() { messages <- "ping" }()

	msg := <-messages
	fmt.Println(msg)
}
