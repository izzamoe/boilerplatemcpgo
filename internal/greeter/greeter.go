package greeter

import "fmt"

type Greeter struct {
	greetings map[string]string
}

func New() *Greeter {
	return &Greeter{
		greetings: map[string]string{
			"en": "Hello",
			"es": "Hola",
			"fr": "Bonjour",
			"id": "Halo",
		},
	}
}

func (g *Greeter) Greet(name, language string) string {
	greeting, ok := g.greetings[language]
	if !ok {
		greeting = g.greetings["en"]
	}

	return fmt.Sprintf("%s, %s! 👋", greeting, name)
}
