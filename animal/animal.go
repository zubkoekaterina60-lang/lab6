package animal

import (
	"fmt"
	"math/rand"
)

// LivingBeing — интерфейс, общий для всех существ.
type LivingBeing interface {
	Eat()
	Sleep()
	Move()
	MakeSound()
	Grow()
}

// Animal — базовый тип.
type Animal struct {
	name   string
	age    int
	weight float64
	energy int
}

// NewAnimal — конструктор.
func NewAnimal(name string, age int, weight float64) *Animal {
	return &Animal{name: name, age: age, weight: weight, energy: 100}
}

func (a *Animal) Eat() {
	food := rand.Float64()*0.8 + 0.2
	a.weight += food
	a.energy += rand.Intn(30) + 10
	if a.energy > 100 {
		a.energy = 100
	}
	fmt.Printf("%s поел %.2f кг еды. Вес: %.2f, Энергия: %d\n", a.name, food, a.weight, a.energy)
}

func (a *Animal) Sleep() {
	oldEnergy := a.energy
	a.energy = 100
	fmt.Printf("%s поспал. Энергия восстановлена с %d до 100\n", a.name, oldEnergy)
}

func (a *Animal) Move() {
	if a.energy < 10 {
		fmt.Printf("%s нет сил двигаться\n", a.name)
		return
	}
	spent := rand.Intn(15) + 5
	if spent > a.energy {
		spent = a.energy
	}
	a.energy -= spent
	fmt.Printf("%s подвигался, потратил %d энергии. Осталось: %d\n", a.name, spent, a.energy)
}

func (a *Animal) MakeSound() {
	sounds := []string{"Рррр!", "Хррр!", "Уууу!", "Фыр-фыр"}
	sound := sounds[rand.Intn(len(sounds))]
	fmt.Printf("%s издаёт звук: %s\n", a.name, sound)
}

func (a *Animal) Grow() {
	a.age++
	growth := rand.Float64()*2 + 0.5
	a.weight += growth
	fmt.Printf("%s стал старше: %d лет, вес увеличился на %.2f кг\n", a.name, a.age, growth)
}

// Геттеры / сеттеры
func (a *Animal) GetName() string  { return a.name }
func (a *Animal) SetName(n string) { a.name = n }
func (a *Animal) GetAge() int      { return a.age }
func (a *Animal) GetWeight() float64 { return a.weight }

// NEW: методы доступа к неэкспортируемым полям, чтобы другие пакеты могли влиять на состояние.
func (a *Animal) GetEnergy() int           { return a.energy }
func (a *Animal) AddEnergy(delta int) {    // увеличивает энергию, но не выше 100
	a.energy += delta
	if a.energy > 100 {
		a.energy = 100
	}
}
func (a *Animal) SpendEnergy(amount int) bool {  // тратит энергию, если хватает
	if a.energy < amount {
		return false
	}
	a.energy -= amount
	return true
}
func (a *Animal) AddWeight(delta float64) { a.weight += delta }