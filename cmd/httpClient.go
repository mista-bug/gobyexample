/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

// httpClientCmd represents the httpClient command
var httpClientCmd = &cobra.Command{
	Use:   "httpClient",
	Short: "https://gobyexample.com/http-client",
	Run: func(cmd *cobra.Command, args []string) {
		httpClientInit()
	},
}

func init() {
	rootCmd.AddCommand(httpClientCmd)
}

func httpClientInit() {

	resp, err := http.Get("https://gobyexample.com")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status)

	scanner := bufio.NewScanner(resp.Body)
	for i := 0; scanner.Scan() && i < 5; i++ {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
