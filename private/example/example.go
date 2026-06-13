package example

type Person struct {
	name string
	age int
}


func NewPerson(name string, age int) Person {
    return Person{name: name, age: age}
}


func (p *Person) SetName(name string) {
	p.name = name
}


func (p *Person) GetName() string {
	return p.name
}

func GetAge(p Person) int {
	return p.age
}

func getPersonAge(p Person) int {
	return p.age
}