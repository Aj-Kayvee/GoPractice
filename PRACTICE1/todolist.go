package kayvee

import "fmt"

func ToDo() {
	toDoList := []string{} 
	toDoList = append(toDoList, "Setup Project", "Buildup API", "Write Tests" )
	
	fmt.Println(toDoList)
}