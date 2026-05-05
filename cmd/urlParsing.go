/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"net"
	"net/url"

	"github.com/spf13/cobra"
)

// urlParsingCmd represents the urlParsing command
var urlParsingCmd = &cobra.Command{
	Use:   "urlParsing",
	Short: "https://gobyexample.com/url-parsing",
	Run: func(cmd *cobra.Command, args []string) {
		urlParsingInit()
	},
}

func init() {
	rootCmd.AddCommand(urlParsingCmd)
}

func urlParsingInit() {

	s := "postgres://user:pass@host.com:5432/path?k=v#f"

	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}

	fmt.Println(u.Scheme)

	fmt.Println(u.User)
	fmt.Println(u.User.Username())
	p, _ := u.User.Password()
	fmt.Println(p)

	fmt.Println(u.Host)
	host, port, _ := net.SplitHostPort(u.Host)
	fmt.Println(host)
	fmt.Println(port)

	fmt.Println(u.Path)
	fmt.Println(u.Fragment)

	fmt.Println(u.RawQuery)
	m, _ := url.ParseQuery(u.RawQuery)
	fmt.Println(m)
	fmt.Println(m["k"][0])
}
