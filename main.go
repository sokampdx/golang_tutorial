package main

import "fmt"

func main() {
	shortCourse := "Watch Go crash course"
	longCourse := "Watch Golang Full Course"
	reward := "Reward myself with a cheesecake"

	taskItems := []string{shortCourse, longCourse, reward}

	fmt.Println("####### Welcome to our TodoList App!")
	printTasks(taskItems)

	taskItems = addTask(taskItems, "Go for a walk")
	printTasks(taskItems)

}

func printTasks(taskItems []string) {
	fmt.Println("List of my Todos")
	for idx, task := range taskItems {
		// fmt.Println(idx+1, task)
		fmt.Printf("%d. %s\n", idx+1, task)
	}
}

func addTask(taskItems []string, newTask string) []string {
	updatedTaskItems := append(taskItems, newTask)
	return updatedTaskItems
}
