package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new polyenv environment",
	Long:  `Initialize a new polyenv environment by creating an envlock.toml template in the current directory.`,
	Run: func(cmd *cobra.Command, args []string) {
		configPath := "envlock.toml"
		if _, err := os.Stat(configPath); err == nil {
			fmt.Printf("envlock.toml already exists in current directory\n")
			return
		}

		template := `# polyenv configuration
# Define your tools and environment variables here

[env]
# Example environment variables
# APP_ENV = "development"
# API_KEY = "your-api-key"

[tools]
# Define tools with their versions
# terraform = "1.9.0"
# jq = "1.7.1"
# node = "20.10.0"
`

		if err := os.WriteFile(configPath, []byte(template), 0644); err != nil {
			fmt.Printf("Error creating envlock.toml: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Created envlock.toml template\n")
		fmt.Printf("Edit it to define your tools and environment variables\n")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
