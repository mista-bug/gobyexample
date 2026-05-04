/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// channelDirectionCmd represents the channelDirection command
var channelDirectionCmd = &cobra.Command{
	Use:   "channelDirection",
	Short: "When using channels as function parameters, you can specify if a channel is meant to only send or receive values. This specificity increases the type-safety of the program.",
	Run: func(cmd *cobra.Command, args []string) {
		channelDirectionInit()
	},
}

func init() {
	rootCmd.AddCommand(channelDirectionCmd)
}

func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func channelDirectionInit() {
	pings := make(chan string, 1)
	pongs := make(chan string, 1)
	ping(pings, "passed message")
	pong(pings, pongs)
	fmt.Println(<-pongs)
}
