/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// structEmbeddingCmd represents the structEmbedding command
var structEmbeddingCmd = &cobra.Command{
	Use:   "structEmbedding",
	Short: "https://gobyexample.com/struct-embedding",
	Run: func(cmd *cobra.Command, args []string) {
		structEmbeddingInit()
	},
}

func init() {
	rootCmd.AddCommand(structEmbeddingCmd)
}

type base struct {
	num int
}

func (b base) describe() string {
	return fmt.Sprintf("base with num=%v", b.num)
}

type container struct {
	base
	str string
}

func structEmbeddingInit() {

	co := container{
		base: base{
			num: 1,
		},
		str: "some name",
	}

	fmt.Printf("co={num: %v, str: %v}\n", co.num, co.str)

	fmt.Println("also num:", co.base.num)

	fmt.Println("describe:", co.describe())

	type describer interface {
		describe() string
	}

	var d describer = co
	fmt.Println("describer:", d.describe())
}
