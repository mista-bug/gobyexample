/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// channelBufferingCmd represents the channelBuffering command
var channelBufferingCmd = &cobra.Command{
	Use:   "channelBuffering",
	Short: "https://gobyexample.com/channel-buffering",
	Run: func(cmd *cobra.Command, args []string) {
		channelBufferingInit()
	},
}

func init() {
	rootCmd.AddCommand(channelBufferingCmd)
}

func channelBufferingInit() {
	messages := make(chan string, 2)
	messages <- "buffered"
	messages <- "channel"
	fmt.Println(<-messages)
	fmt.Println(<-messages)
}
