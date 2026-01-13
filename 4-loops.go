package main

import "fmt"

func main() {
  var shortGolang = "Go Short"
  var fullGolang = "Go Full"
  var rewardDessert = "Go Reward"

  var taskItems = []string{shortGolang, fullGolang, rewardDessert}

  fmt.Println("Todolist App!")
  fmt.Println("List of my Todos")

  for index, task := range taskItems {
    fmt.Printf("%d: %s\n", index+1, task)
  }
}
