/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	b64 "encoding/base64"
	"fmt"

	"github.com/spf13/cobra"
)

// base64EncodingCmd represents the base64Encoding command
var base64EncodingCmd = &cobra.Command{
	Use:   "base64Encoding",
	Short: "https://gobyexample.com/base64-encoding",
	Run: func(cmd *cobra.Command, args []string) {
		base64EncodingInit()
	},
}

func init() {
	rootCmd.AddCommand(base64EncodingCmd)
}

func base64EncodingInit() {

	data := "abc123!?$*&()'-=@~"

	sEnc := b64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println(sEnc)

	sDec, _ := b64.StdEncoding.DecodeString(sEnc)
	fmt.Println(string(sDec))
	fmt.Println()

	uEnc := b64.URLEncoding.EncodeToString([]byte(data))
	fmt.Println(uEnc)
	uDec, _ := b64.URLEncoding.DecodeString(uEnc)
	fmt.Println(string(uDec))
}
