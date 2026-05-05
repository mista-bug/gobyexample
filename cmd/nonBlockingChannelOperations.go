/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// nonBlockingChannelOperationsCmd represents the nonBlockingChannelOperations command
var nonBlockingChannelOperationsCmd = &cobra.Command{
	Use:   "nonBlockingChannelOperations",
	Short: "https://gobyexample.com/non-blocking-channel-operations",
	Run: func(cmd *cobra.Command, args []string) {
		// fmt.Println("nonBlockingChannelOperations called")
		nonBlockingChannelOperationsInit()
	},
}

func init() {
	rootCmd.AddCommand(nonBlockingChannelOperationsCmd)
}

func nonBlockingChannelOperationsInit() {
	messages := make(chan string)
	signals := make(chan bool)

	select {
	case msg := <-messages:
		fmt.Println("received message", msg)
	default:
		fmt.Println("no message received")
	}

	msg := "hi"
	select {
	case messages <- msg:
		fmt.Println("sent message", msg)
	default:
		fmt.Println("no message sent")
	}

	select {
	case msg := <-messages:
		fmt.Println("received message", msg)
	case sig := <-signals:
		fmt.Println("received signal", sig)
	default:
		fmt.Println("no activity")
	}
}
