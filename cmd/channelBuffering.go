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
	Use:  "channelBuffering",
	Long: `By default channels are unbuffered, meaning that they will only accept sends (chan <-) if there is a corresponding receive (<- chan) ready to receive the sent value. Buffered channels accept a limited number of values without a corresponding receiver for those values.`,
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
