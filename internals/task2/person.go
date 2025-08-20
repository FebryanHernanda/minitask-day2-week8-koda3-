package task2

import "fmt"

type Person struct {
	Name    string
	Address string
	Phone   string
}

func NewPerson(name, address, phoneNumber string) *Person {
	return &Person{
		Name:    name,
		Address: address,
		Phone:   phoneNumber,
	}
}

func (p Person) ShowPerson() {
	fmt.Println("======Person Data======")
	fmt.Printf("Name: %s\nAddress: %s\nPhone: %s\n", p.Name, p.Address, p.Phone)
}

func (p *Person) Greet() {
	fmt.Println("======Greetings======")
	fmt.Printf("Hello %s ! How Are you today?\n", p.Name)
}

func (p *Person) SetName(newName string) {
	p.Name = newName
}
