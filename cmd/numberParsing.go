/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// numberParsingCmd represents the numberParsing command
var numberParsingCmd = &cobra.Command{
	Use:   "numberParsing",
	Short: "https://gobyexample.com/number-parsing",
	Run: func(cmd *cobra.Command, args []string) {
		numberParsingInit()
	},
}

func init() {
	rootCmd.AddCommand(numberParsingCmd)
}

func numberParsingInit() {

	f, _ := strconv.ParseFloat("1.234", 64)
	fmt.Println(f)

	i, _ := strconv.ParseInt("123", 0, 64)
	fmt.Println(i)

	d, _ := strconv.ParseInt("0x1c8", 0, 64)
	fmt.Println(d)

	u, _ := strconv.ParseUint("789", 0, 64)
	fmt.Println(u)

	k, _ := strconv.Atoi("135")
	fmt.Println(k)

	_, e := strconv.Atoi("wat")
	fmt.Println(e)
}
