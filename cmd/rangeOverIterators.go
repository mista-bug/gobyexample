/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// rangeOverIteratorsCmd represents the rangeOverIterators command
var rangeOverIteratorsCmd = &cobra.Command{
	Use:   "rangeOverIterators",
	Short: "Starting with version 1.23, Go has added support for iterators, which lets us range over pretty much anything!",
	Run: func(cmd *cobra.Command, args []string) {
		roiInit()
	},
}

func init() {
	rootCmd.AddCommand(rangeOverIteratorsCmd)
}

type ROIList[T any] struct {
	head, tail *ROIElement[T]
}

type ROIElement[T any] struct {
	next *ROIElement[T]
	val  T
}

func (lst *ROIList[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &ROIElement[T]{val: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &ROIElement[T]{val: v}
		lst.tail = lst.tail.next
	}
}

func (lst *ROIList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {

		for e := lst.head; e != nil; e = e.next {
			if !yield(e.val) {
				return
			}
		}
	}
}

func genFib() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1

		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

func roiInit() {
	lst := ROIList[int]{}
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)

	for e := range lst.All() {
		fmt.Println(e)
	}

	all := slices.Collect(lst.All())
	fmt.Println("all:", all)

	for part := range strings.SplitSeq("go-by-example", "-") {
		fmt.Printf("part: %s\n", part)
	}

	for n := range genFib() {

		if n >= 10 {
			break
		}
		fmt.Println(n)
	}
}
