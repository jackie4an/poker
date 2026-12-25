package game

import (
	"time"

	"github.com/jackie4an/poker/internal/model"
)

type PlayerState string

const (
	PlayerIdle    PlayerState = "PLAYER_IDLE"
	PlayerActive  PlayerState = "PLAYER_ACTIVE"
	PlayerWaiting PlayerState = "PLAYER_WAITING"
	PlayerFolded  PlayerState = "PLAYER_FOLDED"
)

type PlayerSnapshot struct {
	UserID            string        `json:"user_id"`
	Cards             []model.Card  `json:"cards"`
	Seat              byte          `json:"seat"`
	Bet               int64         `json:"bet"`
	Stack             int64         `json:"stack"`
	Balance           int64         `json:"balance"`
	State             PlayerState   `json:"state"`
	HasCards          bool          `json:"has_cards"`
	IdleTimeRemaining time.Duration `json:"idle_time_remaining"`
}

type Event string

const (
	PlayerJoinEvent Event = "PLAYER_JOIN"
)

type GameStage string

const (
	IdleStage     GameStage = "IDLE"
	InitStage     GameStage = "INIT_HANDS"
	PreflopStage  GameStage = "PREFLOP"
	FlopStage     GameStage = "FLOP"
	TurnStage     GameStage = "TURN"
	RiverStage    GameStage = "RIVER"
	ShowdownStage GameStage = "SHOWDOWN"
)

type GameSnapshot struct {
	SessionID string           `json:"session_id"`
	Event     Event            `json:"event"`
	Seq       int64            `json:"seq"`
	Stage     GameStage        `json:"stage"`
	Pot       int64            `json:"pot"`
	Players   []PlayerSnapshot `json:"players"`
	Board     []model.Card     `json:"board"`
}

func (gs GameSnapshot) WithProtectExcept(userID string) GameSnapshot {
	protectedPlayers := make([]PlayerSnapshot, len(gs.Players))
	for i, p := range gs.Players {
		pp := p
		if p.UserID == userID || (gs.Stage == ShowdownStage && p.State == PlayerActive) {
			pp.Cards = append([]model.Card(nil), p.Cards...)
		} else {
			pp.Cards = nil
		}
		protectedPlayers[i] = pp
	}
	return GameSnapshot{
		SessionID: gs.SessionID,
		Event:     gs.Event,
		Seq:       gs.Seq,
		Stage:     gs.Stage,
		Pot:       gs.Pot,
		Players:   protectedPlayers,
		Board:     append([]model.Card(nil), gs.Board...),
	}
}
