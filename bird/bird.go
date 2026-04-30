package bird

import (
	"example.com/animal"
	"fmt"
	"math/rand"
)

type Bird struct {
	animal.Animal
	wingSpan float64
	canFly   bool
}

func NewBird(name string, age int, weight float64, wingSpan float64, canFly bool) *Bird {
	return &Bird{
		Animal:   *animal.NewAnimal(name, age, weight),
		wingSpan: wingSpan,
		canFly:   canFly,
	}
}

func (b *Bird) Fly() {
	if !b.canFly {
		fmt.Printf("%s не умеет летать\n", b.GetName())
		return
	}
	if b.GetEnergy() < 20 { // NEW: вместо b.energy
		fmt.Printf("%s устал лететь\n", b.GetName())
		return
	}
	distance := rand.Float64()*100 + 20
	spent := rand.Intn(25) + 10
	if !b.SpendEnergy(spent) { // NEW: трата энергии через метод
		fmt.Printf("%s не хватило сил на полёт\n", b.GetName())
		return
	}
	fmt.Printf("%s пролетел %.2f метров! Потратил %d энергии. Размах: %.2f\n",
		b.GetName(), distance, spent, b.wingSpan)
}

func (b *Bird) BuildNest() {
	spent := rand.Intn(10) + 2
	if !b.SpendEnergy(spent) { // NEW
		fmt.Printf("%s слишком устал строить гнездо\n", b.GetName())
		return
	}
	materials := []string{"веток", "прутьев", "листьев", "пёрышек"}
	material := materials[rand.Intn(len(materials))]
	fmt.Printf("%s строит гнездо из %s, потратил %d энергии\n", b.GetName(), material, spent)
}

func (b *Bird) LayEgg() {
	if b.GetWeight() < 0.3 { // NEW: GetWeight вместо b.weight
		fmt.Printf("%s слишком лёгкая, чтобы отложить яйцо\n", b.GetName())
		return
	}
	eggWeight := rand.Float64()*0.05 + 0.02
	b.AddWeight(-eggWeight) // NEW: используем AddWeight
	count := rand.Intn(3) + 1
	fmt.Printf("%s отложил %d яйца(иц) общим весом %.3f кг\n", b.GetName(), count, eggWeight)
}

func (b *Bird) FindFood() {
	found := rand.Intn(30) + 5
	b.AddEnergy(found) // NEW: вместо прямого b.energy += found
	foodTypes := []string{"червячков", "зёрнышки", "ягодки", "жучков"}
	food := foodTypes[rand.Intn(len(foodTypes))]
	fmt.Printf("%s нашёл %s и восстановил %d энергии\n", b.GetName(), food, found)
}

// MakeSound переопределяет метод базового Animal.
func (b *Bird) MakeSound() {
	songs := []string{"Чик-чирик!", "Фью-фью!", "Свист!", "Трень-брень!"}
	song := songs[rand.Intn(len(songs))]
	fmt.Printf("%s поёт: %s\n", b.GetName(), song)
}

func (b *Bird) GetWingSpan() float64  { return b.wingSpan }
func (b *Bird) SetWingSpan(s float64) { b.wingSpan = s }
