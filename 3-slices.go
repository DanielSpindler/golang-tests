package main

import "fmt"

func main() {
  var shortGolang = "Go Short"
  var fullGolang = "Go Full"
  var rewardDessert = "Go Reward"

  taskItems := []string {shortGolang, fullGolang, rewardDessert}

  fmt.Println("Todolist App!")
	
  fmt.Println("List of my Todos")
  fmt.Println("Tasks:", taskItems)
}