/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"math/rand/v2"

	"github.com/spf13/cobra"
)

// randomNumbersCmd represents the randomNumbers command
var randomNumbersCmd = &cobra.Command{
	Use:   "randomNumbers",
	Short: "https://gobyexample.com/random-numbers",
	Run: func(cmd *cobra.Command, args []string) {
		randomNumbersInit()
	},
}

func init() {
	rootCmd.AddCommand(randomNumbersCmd)
}

func randomNumbersInit() {

	fmt.Print(rand.IntN(100), ",")
	fmt.Print(rand.IntN(100))
	fmt.Println()

	fmt.Println(rand.Float64())

	fmt.Print((rand.Float64()*5)+5, ",")
	fmt.Print((rand.Float64() * 5) + 5)
	fmt.Println()

	s2 := rand.NewPCG(42, 1024)
	r2 := rand.New(s2)
	fmt.Print(r2.IntN(100), ",")
	fmt.Print(r2.IntN(100))
	fmt.Println()

	s3 := rand.NewPCG(42, 1024)
	r3 := rand.New(s3)
	fmt.Print(r3.IntN(100), ",")
	fmt.Print(r3.IntN(100))
	fmt.Println()
}
