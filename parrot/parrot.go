package parrot

import (
	"fmt"
	"math/rand"

	"example.com/bird"
)

type Parrot struct {
	bird.Bird
	vocabulary []string
	mood       string
}

func NewParrot(name string, age int, weight float64, wingSpan float64, canFly bool) *Parrot {
	return &Parrot{
		Bird:       *bird.NewBird(name, age, weight, wingSpan, canFly),
		vocabulary: []string{"Привет", "Пока", "Кеша хороший"},
		mood:       "хорошее",
	}
}

func (p *Parrot) LearnWord(word string) {
	for _, w := range p.vocabulary {
		if w == word {
			fmt.Printf("%s уже знает слово '%s'\n", p.GetName(), word)
			return
		}
	}
	p.vocabulary = append(p.vocabulary, word)
	fmt.Printf("%s выучил '%s'! Всего слов: %d\n", p.GetName(), word, len(p.vocabulary))
}

func (p *Parrot) Speak() {
	if len(p.vocabulary) == 0 {
		fmt.Printf("%s пока молчит\n", p.GetName())
		return
	}
	word := p.vocabulary[rand.Intn(len(p.vocabulary))]
	fmt.Printf("%s говорит: '%s!'\n", p.GetName(), word)
}

func (p *Parrot) Dance() {
	if p.GetEnergy() < 10 { // NEW: вместо p.energy
		fmt.Printf("%s устал танцевать\n", p.GetName())
		return
	}
	spent := rand.Intn(15) + 5
	if !p.SpendEnergy(spent) { // NEW
		return
	}
	dances := []string{"вальс", "рок-н-ролл", "хип-хоп", "сальсу"}
	dance := dances[rand.Intn(len(dances))]
	fmt.Printf("%s танцует %s! Потратил %d энергии. Настроение: %s\n",
		p.GetName(), dance, spent, p.mood)
}

func (p *Parrot) ChangeMood(mood string) {
	old := p.mood
	p.mood = mood
	fmt.Printf("%s изменил настроение с '%s' на '%s'\n", p.GetName(), old, mood)
}

// MakeSound переопределён.
func (p *Parrot) MakeSound() {
	if len(p.vocabulary) > 0 {
		word := p.vocabulary[rand.Intn(len(p.vocabulary))]
		phrases := []string{
			fmt.Sprintf("%s хочет есть!", word),
			fmt.Sprintf("%s, %s, %s!", word, word, word),
			fmt.Sprintf("Красивый %s", word),
		}
		phrase := phrases[rand.Intn(len(phrases))]
		fmt.Printf("%s говорит: '%s'\n", p.GetName(), phrase)
	} else {
		cries := []string{"Кар!", "Кря!", "Кукареку!"}
		cry := cries[rand.Intn(len(cries))]
		fmt.Printf("%s кричит: %s\n", p.GetName(), cry)
	}
}

func (p *Parrot) GetVocabularySize() int { return len(p.vocabulary) }
func (p *Parrot) GetMood() string        { return p.mood }
