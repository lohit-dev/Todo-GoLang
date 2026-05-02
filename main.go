package main

import (
	"fmt"
	"os"
	"todo/cli"
	"todo/commands"
)

const version = "1.0.0"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}

func run() error {
	command, err := cli.Parse(os.Args)
	if err != nil {
		return err
	}

	switch command.Name {
	case "help":
		cli.PrintHelp(os.Stdout)
		return nil
	case "version":
		cli.PrintVersion(os.Stdout, version)
		return nil
	case "add":
		task, err := commands.Add(command.Args)
		if err != nil {
			return err
		}
		cli.PrintTask(task, "Added task: ")
		return nil
	case "list":
		tasks, err := commands.List(command.Args)
		if err != nil {
			return err
		}
		cli.PrintTasks(tasks)
		return nil
	case "update":
		task, err := commands.Update(command.Args)
		if err != nil {
			return err
		}
		cli.PrintTask(task, "Updated task: ")
		return nil
	case "remove":
		id, err := commands.Remove(command.Args)
		if err != nil {
			return err
		}
		cli.PrintRemovedTask(id)
		return nil
	case "complete":
		task, err := commands.Done(command.Args)
		if err != nil {
			return err
		}
		cli.PrintTask(task, "Completed task: ")
		return nil
	default:
		return fmt.Errorf("unsupported command: %s", command.Name)
	}
}
