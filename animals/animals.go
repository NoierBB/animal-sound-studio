package animals

type Dog struct {
	Name  string
	Breed string
}

func (d Dog) MakeSound() string {
	return "Гав-гав"
}

func (d Dog) GetName() string {
	return d.Name
}

type Cat struct {
	Name  string
	Color string
}

func (c Cat) MakeSound() string {
	return "Мяу-мяу"
}

func (c Cat) GetName() string {
	return c.Name
}

type Cow struct {
	Name   string
	Weight int
}

func (c Cow) MakeSound() string {
	return "Му-у-у"
}

func (c Cow) GetName() string {
	return c.Name
}

type SuperDog struct {
	Dog
	Tricks []string
}

func (sd SuperDog) Dance() string {
	return sd.Name + " танцует вальс"
}

func (sd SuperDog) Sleep() string {
	return "Спит по 10 часов"
}

type SuperCat struct {
	Cat
	Lives int
}

func (sc SuperCat) Dance() string {
	return sc.Name + " танцует брейк"
}

func (sc SuperCat) Sleep() string {
	return "Спит по 3 часа"
}
