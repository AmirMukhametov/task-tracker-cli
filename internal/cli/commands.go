package cli

import (
	"flag"
	"os"
)

func HandleAddTask(addCmd *flag.FlagSet, title, description, priority *string) {
	addCmd.Parse(os.Args[2:])
}
