package animals

type SoundMaker interface {
	MakeSound() string
	GetName() string
}

type ExtraFutures interface {
	Dance() string
	Sleep() string
}

type SuperAnimal interface {
	SoundMaker
	ExtraFutures
}
