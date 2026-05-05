/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// rangeOverChannelsCmd represents the rangeOverChannels command
var rangeOverChannelsCmd = &cobra.Command{
	Use:   "rangeOverChannels",
	Short: "https://gobyexample.com/range-over-channels",
	Run: func(cmd *cobra.Command, args []string) {
		// fmt.Println("rangeOverChannels called")
		rangeOverChannelsInit()
	},
}

func init() {
	rootCmd.AddCommand(rangeOverChannelsCmd)
}

func rangeOverChannelsInit() {

	queue := make(chan string, 2)
	queue <- "one"
	queue <- "two"
	close(queue)

	for elem := range queue {
		fmt.Println(elem)
	}
}
