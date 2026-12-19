package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	addTitle := addCmd.String("title", "", "Task title")
	addDescription := addCmd.String("description", "", "Description task")
	addPriority := addCmd.String("priority", "", "Priority task")

	switch os.Args[1] {
	case "add":
		HandleAddTask(addCmd, addTitle, addDescription, addPriority)
		fmt.Println()
	}
}
