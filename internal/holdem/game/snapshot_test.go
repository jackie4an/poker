package game_test

import (
	"testing"

	"github.com/jackie4an/poker/internal/holdem/game"
	"github.com/jackie4an/poker/internal/model"
)

func createPlayer(
	t *testing.T,
	uid string,
	cards []model.Card,
	state game.PlayerState,
) game.PlayerSnapshot {
	t.Helper()
	return game.PlayerSnapshot{
		UserID:   uid,
		Cards:    cards,
		Balance:  1000,
		State:    state,
		HasCards: true,
	}
}

func createPlayers(t *testing.T, players ...game.PlayerSnapshot) []game.PlayerSnapshot {
	t.Helper()
	return players
}

func isProtected(t *testing.T, players []game.PlayerSnapshot, uid string) bool {
	t.Helper()
	for _, p := range players {
		has := p.Cards != nil
		if p.UserID == uid && !has {
			return false
		}
		if p.UserID != uid && has {
			return false
		}
	}
	return len(players) > 0
}

func TestGameSnapshot(t *testing.T) {
	t.Parallel()
	defaultCards := []model.Card{
		{Rank: model.Four, Suit: model.Diamonds},
		{Rank: model.Two, Suit: model.Diamonds},
	}
	idlePlayer := func(id string) game.PlayerSnapshot {
		return createPlayer(t, id, defaultCards, game.PlayerIdle)
	}
	activePlayer := func(id string) game.PlayerSnapshot {
		return createPlayer(t, id, defaultCards, game.PlayerActive)
	}
	foldedPlayer := func(id string) game.PlayerSnapshot {
		return createPlayer(t, id, defaultCards, game.PlayerFolded)
	}
	defaultGs := game.GameSnapshot{
		SessionID: "456",
		Seq:       1,
		Stage:     game.FlopStage,
	}
	showdownGs := game.GameSnapshot{
		SessionID: "456",
		Seq:       1,
		Stage:     game.ShowdownStage,
	}

	tests := []struct {
		name          string
		players       []game.PlayerSnapshot
		gs            game.GameSnapshot
		wantProtected bool
	}{
		{
			name:          "default: player active",
			players:       createPlayers(t, activePlayer("1"), activePlayer("2")),
			gs:            defaultGs,
			wantProtected: true,
		},
		{
			name:          "showdown: player active",
			players:       createPlayers(t, activePlayer("1"), activePlayer("2")),
			gs:            showdownGs,
			wantProtected: false,
		},
		{
			name:          "default: player folded",
			players:       createPlayers(t, activePlayer("1"), foldedPlayer("2")),
			gs:            defaultGs,
			wantProtected: true,
		},
		{
			name:          "showdown: player folded",
			players:       createPlayers(t, activePlayer("1"), foldedPlayer("2")),
			gs:            showdownGs,
			wantProtected: true,
		},
		{
			name:          "default: player idle",
			players:       createPlayers(t, activePlayer("1"), idlePlayer("2")),
			gs:            defaultGs,
			wantProtected: true,
		},
		{
			name:          "showdown: player idle",
			players:       createPlayers(t, activePlayer("1"), idlePlayer("2")),
			gs:            showdownGs,
			wantProtected: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.gs.Players = tc.players
			p := tc.players[0]
			pgs := tc.gs.WithProtectExcept(p.UserID)
			got := isProtected(t, pgs.Players, p.UserID)
			if got != tc.wantProtected {
				t.Errorf(
					"want protected: %t, got %t; players: %v",
					tc.wantProtected,
					got,
					pgs.Players,
				)
				t.Log(pgs)
			}
		})
	}
}
