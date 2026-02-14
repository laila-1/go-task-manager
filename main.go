package main

import (
	"fmt"
	"time"
)

type task struct {
	name      string
	important bool
	urgent    bool
	time      int
}

func addTask(list []task) []task {
	var title string
	var i, u bool

	fmt.Println("Enter the task's name.")
	fmt.Scan(&title)
	fmt.Println("Is this task important? (1 if yes, 0 if no)")
	fmt.Scan(&i)
	fmt.Println("Is this task urgent? (1 if yes, 0 if no)")
	fmt.Scan(&u)

	newTask := task{
		name:      title,
		important: i,
		urgent:    u,
		time:      0,
	}

	list = append(list, newTask)
	fmt.Println("The task has been added!", "\n", "\n")
	return list
}

func printTask(current task) {
	fmt.Println("\n")
	fmt.Println("Task: ", current.name)
	fmt.Println("    Info: ")
	if current.important {
		fmt.Println("Important")
	}
	if current.urgent {
		fmt.Println("Urgent")
	}
	fmt.Println("Time spent:", current.time, "seconds\n")
}

func startingTask(list []task, name string) []task {
	var found bool = false
	for i, current := range list {
		if current.name == name {
			found = true
			fmt.Println("Starting task:", name)
			fmt.Println("Press enter to stop working!")

			fmt.Scanln()
			start := time.Now()
			fmt.Scanln()
			total := time.Since(start)

			list[i].time += int(total.Seconds())
			fmt.Println("You've spent a total of:", int(total.Seconds()), "seconds on this task.")
		}
	}
	if found == false {
		fmt.Println("Task not found.")
	}
	return list
}

func prioritize(list []task) {
	var first bool = false
	var second bool = false
	var third bool = false

	if len(list) != 0 {
		for _, current := range list {
			if current.important && current.urgent {

				fmt.Println("You should start working on", current.name, "since it's both urgent and important.\n")

				first = true
				break
			}
		}
		if first == false {
			for _, current := range list {
				if current.urgent {

					fmt.Println("You should start working on", current.name, "since it's urgent.\n")

					second = true
					break
				}
			}
		}
		if first == false && second == false {
			fmt.Println("Looks like you have no urgent tasks right now!")
			for _, current := range list {
				if current.important {

					fmt.Println("You could start working on", current.name, "if you'd like. It's important.\n")

					third = true
					break
				}
			}
		}

		if first == false && second == false && third == false {
			fmt.Println("You could start working on", list[0].name, "if you'd like.\n")
		}

	} else {
		fmt.Println("You have no tasks to choose from.\n")
	}

}

func main() {

	list := []task{}

	var done bool = false

	fmt.Println("Welcome to today's work session!")

	for done == false {
		fmt.Println("What would you like to do?\n")
		fmt.Println("1. Add a task.")
		fmt.Println("2. Start working on a task.")
		fmt.Println("3. Show current tasks.")
		fmt.Println("4. Recommend a task to work on.")
		fmt.Println("5. Mark a task as done.")
		fmt.Println("6. Exit.")

		var choice int
		fmt.Println("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			list = addTask(list)

		case 2:
			fmt.Println("Which task would you like to start working on?")
			var startTask string
			fmt.Scan(&startTask)
			list = startingTask(list, startTask)

		case 3:
			if len(list) == 0 {
				fmt.Println("You have no current tasks.\n")
			} else {
				for _, current := range list {
					printTask(current)
				}
				time.Sleep(1 * time.Second)
			}
		case 4:
			prioritize(list)

		case 5:
			var doneTask string

			fmt.Println("Which task would you like to mark as done?")
			fmt.Scan(&doneTask)
			var found bool = false
			for index, current := range list {
				if current.name == doneTask {
					found = true
					list = append(list[:index], list[index+1:]...)
				}
			}
			if found == false {
				fmt.Println("Task not found.\n")
			} else {
				fmt.Println("Task successfully removed!\n")
			}

		case 6:
			done = true
			fmt.Println("Exited the program for today! See you!")

		default:
			fmt.Println("Incorrect option. Please try again.")
			fmt.Scan(&choice)
		}
		time.Sleep(1 * time.Second)
	}
}
