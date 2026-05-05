/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// signalsCmd represents the signals command
var signalsCmd = &cobra.Command{
	Use:   "signals",
	Short: "https://gobyexample.com/signals",
	Run: func(cmd *cobra.Command, args []string) {
		signalsInit()
	},
}

func init() {
	rootCmd.AddCommand(signalsCmd)
}

func signalsInit() {

	ctx, stop := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	fmt.Println("awaiting signal")
	<-ctx.Done()

	fmt.Println()
	fmt.Println(context.Cause(ctx))
	fmt.Println("exiting")
}
