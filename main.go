package main

import "fmt"

type Person struct {
	Name string
	Age  int
	IsStudent bool
}

func main() {
	person1 := Person{Name: "KING", Age: 20, IsStudent: true}
	person2 := Person{Name: "Joe", Age: 21, IsStudent: false}

	persons :=[]Person{person1, person2}

	for _, p := range persons {
		fmt.Printf("%s is %d years old, and is student: %t\n", p.Name, p.Age, p.IsStudent)
	}
}