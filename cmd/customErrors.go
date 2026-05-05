/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// customErrorsCmd represents the customErrors command
var customErrorsCmd = &cobra.Command{
	Use:   "customErrors",
	Short: "https://gobyexample.com/custom-errors",
	Run: func(cmd *cobra.Command, args []string) {
		customErrorsInit()
	},
}

func init() {
	rootCmd.AddCommand(customErrorsCmd)
}

type argError struct {
	arg     int
	message string
}

func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.message)
}

func customErrorsf(arg int) (int, error) {
	if arg == 42 {

		return -1, &argError{arg, "can't work with it"}
	}
	return arg + 3, nil
}

func customErrorsInit() {

	_, err := customErrorsf(42)
	if ae, ok := errors.AsType[*argError](err); ok {
		fmt.Println(ae.arg)
		fmt.Println(ae.message)
	} else {
		fmt.Println("err doesn't match argError")
	}
}
