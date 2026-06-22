/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/victormf2/criss/test/internal/mock/generator"
)

var source string
var destination string

// mockgenCmd represents the mockgen command
var mockgenCmd = &cobra.Command{
	Use:   "mockgen",
	Short: "Generates mocks for exported interfaces.",
	Run: func(cmd *cobra.Command, args []string) {
		err := generator.GenerateMocks(generator.GenerateMockConfig{
			SourceFilename:      source,
			DestinationFilename: destination,
		})
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}
	},
}

func init() {
	mockgenCmd.Flags().StringVarP(&source, "source", "s", "", "file to read exported interfaces from")
	mockgenCmd.Flags().StringVarP(&destination, "destination", "d", "", "output file with generated mocks")
	err := mockgenCmd.MarkFlagRequired("source")
	if err != nil {
		panic(err)
	}
	err = mockgenCmd.MarkFlagRequired("destination")
	if err != nil {
		panic(err)
	}

	rootCmd.AddCommand(mockgenCmd)
}
