package main

import (
	"fmt"
	"net/http"
)

var shortCourse = "Watch Go crash course"
var longCourse = "Watch Golang Full Course"
var reward = "Reward myself with a cheesecake"

var taskItems = []string{shortCourse, longCourse, reward}

func main() {
	fmt.Println("####### Welcome to our TodoList App!")

	http.HandleFunc("/", helloUser)
	http.HandleFunc("/show-tasks", showTasks)
	http.ListenAndServe(":8080", nil)

}

func showTasks(writer http.ResponseWriter, request *http.Request) {
	for _, task := range taskItems {
		fmt.Fprintln(writer, task)
	}
}

func helloUser(writer http.ResponseWriter, request *http.Request) {
	greeting := "Hello user, Welcome to our TodoList App!"
	fmt.Fprintln(writer, greeting)
}
