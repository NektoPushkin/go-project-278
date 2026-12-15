package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run main.go api [flags]     - Start the API server")
		fmt.Println("  go run main.go migrate <cmd>   - Run database migrations")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  go run main.go api")
		fmt.Println("  go run main.go api -port=3000 -db=./custom.db")
		fmt.Println("  go run main.go migrate up")
		os.Exit(1)
	}
}
