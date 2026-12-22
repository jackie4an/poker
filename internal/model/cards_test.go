package model_test

import (
	"testing"

	"github.com/jackie4an/poker/internal/model"
)

func TestNewFrenchDeck(t *testing.T) {
	t.Parallel()
	want := [52]model.Card{
		{model.Two, model.Clubs},
		{model.Two, model.Diamonds},
		{model.Two, model.Hearts},
		{model.Two, model.Spades},
		{model.Three, model.Clubs},
		{model.Three, model.Diamonds},
		{model.Three, model.Hearts},
		{model.Three, model.Spades},
		{model.Four, model.Clubs},
		{model.Four, model.Diamonds},
		{model.Four, model.Hearts},
		{model.Four, model.Spades},
		{model.Five, model.Clubs},
		{model.Five, model.Diamonds},
		{model.Five, model.Hearts},
		{model.Five, model.Spades},
		{model.Six, model.Clubs},
		{model.Six, model.Diamonds},
		{model.Six, model.Hearts},
		{model.Six, model.Spades},
		{model.Seven, model.Clubs},
		{model.Seven, model.Diamonds},
		{model.Seven, model.Hearts},
		{model.Seven, model.Spades},
		{model.Eight, model.Clubs},
		{model.Eight, model.Diamonds},
		{model.Eight, model.Hearts},
		{model.Eight, model.Spades},
		{model.Nine, model.Clubs},
		{model.Nine, model.Diamonds},
		{model.Nine, model.Hearts},
		{model.Nine, model.Spades},
		{model.Ten, model.Clubs},
		{model.Ten, model.Diamonds},
		{model.Ten, model.Hearts},
		{model.Ten, model.Spades},
		{model.Jack, model.Clubs},
		{model.Jack, model.Diamonds},
		{model.Jack, model.Hearts},
		{model.Jack, model.Spades},
		{model.Queen, model.Clubs},
		{model.Queen, model.Diamonds},
		{model.Queen, model.Hearts},
		{model.Queen, model.Spades},
		{model.King, model.Clubs},
		{model.King, model.Diamonds},
		{model.King, model.Hearts},
		{model.King, model.Spades},
		{model.Ace, model.Clubs},
		{model.Ace, model.Diamonds},
		{model.Ace, model.Hearts},
		{model.Ace, model.Spades},
	}
	got := model.NewFrenchDeck()

	for i := range want {
		if want[i] != got[i] {
			t.Errorf("pos %d want %s, got %s", i, want[i], got[i])
		}
	}

	line, k := [4]model.Card{}, 0
	for i := range got {
		line[k] = got[i]
		k++
		if k%4 == 0 {
			t.Log(line)
			k = 0
			for j := range line {
				line[j] = model.Card{}
			}
		}
	}
}
