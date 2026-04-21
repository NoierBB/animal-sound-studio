package main

import (
	"animal-sound-studio/animals"
	"fmt"
)

func MakeSound(sm animals.SoundMaker) {
	fmt.Printf("%s говорит %s\n", sm.GetName(), sm.MakeSound())
}

func DescribeAnimal(a interface{}) {
	fmt.Printf("\n==ОПИСАНИЕ ЖИВОТНОГО==\n")

	if sm, ok := a.(animals.SoundMaker); ok {
		fmt.Printf("Имя: %s\n", sm.GetName())
		fmt.Printf("Звук: %s\n", sm.MakeSound())
	}

	switch v := a.(type) {
	case animals.Dog:
		fmt.Printf("Порода: %s\n", v.Breed)
	case animals.Cat:
		fmt.Printf("Цвет: %s\n", v.Color)
	case animals.Cow:
		fmt.Printf("Вес: %dкг\n", v.Weight)
	case animals.SuperDog:
		fmt.Printf("Супер собака! Трюки: %s\n", v.Tricks)
	case animals.SuperCat:
		fmt.Printf("Супер кошка! Жизней: %d\n", v.Lives)
	default:
		fmt.Println("Дополнительной информаци нет")
	}

}

func ShowSuperShow(sa animals.SuperAnimal) {
	fmt.Printf("\n==СУПЕР-ШОУ!==\n")
	fmt.Printf("Звезда: %s\n", sa.GetName())
	fmt.Printf("Звук: %s\n", sa.MakeSound())
	fmt.Printf("Танец: %s\n", sa.Dance())
	fmt.Printf("Сон: %s\n", sa.Sleep())
}

func SoundCheck(performers []animals.SoundMaker) {
	fmt.Println("\n==ЗВУКОВАЯ ПРОВЕРКА==")
	for i, performer := range performers {
		fmt.Printf("%d. %s\n", i+1, performer.MakeSound())
	}
}

func main() {
	dog := animals.Dog{Name: "Рекс", Breed: "Лабрадор"}
	cat := animals.Cat{Name: "Барсик", Color: "Рыжий"}
	cow := animals.Cow{Name: "Буренка", Weight: 157}

	superDog := animals.SuperDog{
		Dog:    animals.Dog{Name: "Чаппи", Breed: "Доберман"},
		Tricks: []string{"Кувырок", "Сальто"},
	}

	superCat := animals.SuperCat{
		Cat:   animals.Cat{Name: "Мурзик", Color: "Черный"},
		Lives: 9,
	}

	fmt.Println("\n==1. ПРОСТЫЕ ЖИВОТНЫЕ==")
	MakeSound(dog)
	MakeSound(cat)
	MakeSound(cow)

	fmt.Println("\n==2. ПРОВЕРКА ТИПОВ==")
	DescribeAnimal(dog)
	DescribeAnimal(cat)
	DescribeAnimal(cow)
	DescribeAnimal(superCat)

	fmt.Println("\n==3. СУПЕР ЖИВОТНЫЕ==")
	ShowSuperShow(superCat)
	ShowSuperShow(superDog)
}
