package main

import "fmt"

// The interface - defines the contract
type Speaker interface {
	Speak() string
}

// First implementation - Dog
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return d.Name + " says Woof!"
}

// Second implementation - Cat
type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return c.Name + " says Meow!"
}

// Third implementation - Cow
type Cow struct {
	Name string
}

func (c Cow) Speak() string {
	return c.Name + " says Moo!"
}

// This function uses the interface
// It doesn't know or care if it gets a Dog or Cat
func MakeSpeak(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	dog := Dog{Name: "Rex"}
	cat := Cat{Name: "Whiskers"}
	cow := Cow{Name: "Bessie"}

	MakeSpeak(cow) // Works!
	MakeSpeak(dog) // Works!
	MakeSpeak(cat) // Also works!
}
