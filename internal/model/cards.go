package model

import (
	"sync"
)

type Rank string

const (
	Two   Rank = "2"
	Three Rank = "3"
	Four  Rank = "4"
	Five  Rank = "5"
	Six   Rank = "6"
	Seven Rank = "7"
	Eight Rank = "8"
	Nine  Rank = "9"
	Ten   Rank = "10"
	Jack  Rank = "J"
	Queen Rank = "Q"
	King  Rank = "K"
	Ace   Rank = "A"
)

type Suit string

const (
	Clubs    Suit = "♣"
	Diamonds Suit = "♦"
	Hearts   Suit = "♥"
	Spades   Suit = "♠"
)

type Card struct {
	Rank Rank
	Suit Suit
}

func (c Card) String() string {
	return string(c.Rank) + string(c.Suit)
}

// var cardView = map[Rank]map[Suit]string{
// 	Two:   {Clubs: "🃒", Diamonds: "🃂", Hearts: "🂲", Spades: "🂢"},
// 	Three: {Clubs: "🃓", Diamonds: "🃃", Hearts: "🂳", Spades: "🂣"},
// 	Four:  {Clubs: "🃔", Diamonds: "🃄", Hearts: "🂴", Spades: "🂤"},
// 	Five:  {Clubs: "🃕", Diamonds: "🃅", Hearts: "🂵", Spades: "🂥"},
// 	Six:   {Clubs: "🃖", Diamonds: "🃆", Hearts: "🂶", Spades: "🂦"},
// 	Seven: {Clubs: "🃗", Diamonds: "🃇", Hearts: "🂷", Spades: "🂧"},
// 	Eight: {Clubs: "🃘", Diamonds: "🃈", Hearts: "🂸", Spades: "🂨"},
// 	Nine:  {Clubs: "🃙", Diamonds: "🃉", Hearts: "🂹", Spades: "🂩"},
// 	Ten:   {Clubs: "🃚", Diamonds: "🃊", Hearts: "🂺", Spades: "🂪"},
// 	Jack:  {Clubs: "🃛", Diamonds: "🃋", Hearts: "🂻", Spades: "🂫"},
// 	Queen: {Clubs: "🃝", Diamonds: "🃍", Hearts: "🂽", Spades: "🂭"},
// 	King:  {Clubs: "🃞", Diamonds: "🃎", Hearts: "🂾", Spades: "🂮"},
// 	Ace:   {Clubs: "🃑", Diamonds: "🃁", Hearts: "🂱", Spades: "🂡"},
// }

var onceFrenchDeck = sync.OnceValue(func() [52]Card {
	var d [52]Card
	ranks := []Rank{Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace}
	suits := []Suit{Clubs, Diamonds, Hearts, Spades}
	for i, rank := range ranks {
		for j, suit := range suits {
			d[i*4+j] = Card{rank, suit}
		}
	}
	return d
})

func NewFrenchDeck() [52]Card {
	return onceFrenchDeck()
}
