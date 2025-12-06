package main

func main() {
	todos := Todos{}
	todos.add("Solve DSA", "Practice 5 problems from leetcode")
	todos.add("Learn LLD", "Cover 5 chapters from algomaster.io")
	todos.toggle(0)
	todos.print()
}
