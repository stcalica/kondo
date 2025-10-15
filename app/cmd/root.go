package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var seperate string
var userLicense string
var interactive bool
var output string
var target string

var rootCmd = &cobra.Command{
	Use:   "kondo",
	Short: "Kondo is a file organization tool built on what gives you joy",
	Long:  `Kondo is a file organization tool built on what gives you joy documentation at`,
	Run:   RootCmd,
}

func RootCmd(cmd *cobra.Command, args []string) {
	fmt.Println("Kondo is a file organization tool built on what gives you joy")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()
	rootCmd.PersistentFlags().StringP("author", "a", "Kyle Calica", "author name for copyright attribution")
	rootCmd.PersistentFlags().StringVarP(&userLicense, "license", "l", "", "name of license for the project")
	rootCmd.PersistentFlags().StringVarP(&seperate, "seperate", "s", "", "seperate files by EXT or WEEK")
	rootCmd.PersistentFlags().BoolVar(&interactive, "interactive", false, "run in interactive mode")
	rootCmd.PersistentFlags().StringVarP(&output, "output", "o", "", "where to move files to")
	rootCmd.PersistentFlags().StringVarP(&target, "target", "target", "", "target directory")

}
