package main

import (
	"fmt"
	"log"
	"os"

	"github.com/marcelgrundig/Food/database"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "up":
		if err := database.MigrateUp(); err != nil {
			log.Fatal(err)
		}
		log.Println("✓ Migrations applied successfully")

	case "down":
		if err := database.MigrateDown(); err != nil {
			log.Fatal(err)
		}
		log.Println("✓ Migrations rolled back successfully")

	case "status":
		if err := database.MigrateStatus(); err != nil {
			log.Fatal(err)
		}

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: migrate [command]")
	fmt.Println("\nCommands:")
	fmt.Println("  up      Apply migrations")
	fmt.Println("  down    Rollback migrations")
	fmt.Println("  status  Show migration status")
}
