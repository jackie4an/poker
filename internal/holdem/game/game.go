package game

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackie4an/poker/internal/app/apperr"
	"github.com/jackie4an/poker/internal/model"
)

var (
	ErrIdleTimeout   = errors.New("idle time expired")
	ErrGameFinished  = errors.New("game finished")
	ErrTableFull     = fmt.Errorf("%w: table is full", apperr.ErrConflict)
	ErrAlreadyExists = fmt.Errorf("%w: already exists", apperr.ErrConflict)
)

type gameState byte

const (
	gameIdle gameState = iota + 1
	gameRunning
	gameFinished
)

// same for players and server
const maxIdleDuration = 5 * time.Minute

type player struct {
	*PlayerSnapshot
	snapBroadcast chan GameSnapshot // buffer 1
	idleTimer     *time.Timer
}

type Game struct {
	id string
	// communication
	cmdQue      chan cmd
	finished    chan struct{}
	externalCtx context.Context
	once        sync.Once
	// board info
	players []*player
	board   []model.Card
	// server config
	seats         byte
	bigBlind      int
	startingStack int64
	// server state info
	state  gameState
	stage  GameStage
	round  int
	pot    int64
	seq    int64
	dealer byte

	idleTimer *time.Timer
}

// New builds new game instance and returns its event channel, which caller should start
// listen to. The context that caller passes is context to stop entire game, so it should
// not be simple request context, which has short TTL
func New(ctx context.Context, seats byte, bigBlind int) (*Game, error) {
	var v apperr.ValidationError
	validateSeats(&v, seats)
	validateBigBlind(&v, bigBlind)
	if err := v.Err(); err != nil {
		return nil, err
	}

	g := &Game{
		id:            uuid.NewString(),
		cmdQue:        make(chan cmd),
		finished:      make(chan struct{}),
		externalCtx:   ctx,
		once:          sync.Once{},
		players:       make([]*player, seats),
		board:         nil,
		seats:         seats,
		bigBlind:      bigBlind,
		startingStack: int64(bigBlind) * 100,
		state:         gameIdle,
		stage:         IdleStage,
		round:         0,
		pot:           0,
		seq:           0,
		dealer:        0,
		idleTimer:     nil,
	}

	return g, nil
}

func (g *Game) Run() error {
	defer g.Close()

	if g.state == gameIdle {
		g.idleTimer = time.NewTimer(maxIdleDuration)
	}

	for {
		select {
		case <-g.externalCtx.Done():
			return g.externalCtx.Err()
		case cmd := <-g.cmdQue:
			g.handle(cmd)
		case <-g.idleTimer.C:
			return ErrIdleTimeout
		}
	}
}

type JoinResponse struct {
	Err           error
	Seat          byte
	Stack         int64
	Balance       int64
	SnapBroadcast <-chan GameSnapshot
}

func (g *Game) Join(ctx context.Context, userID string, balance int64) JoinResponse {
	cmd := joinCmd{
		uid:     userID,
		balance: balance,
		resp:    make(chan JoinResponse, 1),
	}

	// send cmd
	select {
	case <-g.finished:
		return JoinResponse{
			Err:     ErrGameFinished,
			Balance: balance,
		}
	case <-ctx.Done():
		return JoinResponse{
			Err:     fmt.Errorf("request context %w", ctx.Err()),
			Balance: balance,
		}
	case g.cmdQue <- cmd:
	}

	// wait for response; should be idempotent
	select {
	case <-g.finished:
		return JoinResponse{
			Err:     ErrGameFinished,
			Balance: balance,
		}
	case <-ctx.Done():
		return JoinResponse{
			Err:     ctx.Err(),
			Balance: balance,
		}
	case resp := <-cmd.resp:
		return resp
	}
}

func (g *Game) Close() {
	g.once.Do(func() {
		close(g.finished)
		g.idleTimer.Stop()
		for _, p := range g.players {
			if p != nil {
				close(p.snapBroadcast)
				if p.idleTimer != nil {
					p.idleTimer.Stop()
				}
			}
		}
	})
}

func (g *Game) handle(cmd cmd) {
	switch cmd := cmd.(type) {
	case joinCmd:
		g.join(cmd)
	}
}

func (g *Game) join(cmd joinCmd) {
	defer close(cmd.resp)

	var v apperr.ValidationError
	validateBalance(&v, g.startingStack, cmd.balance)
	if err := v.Err(); err != nil {
		cmd.resp <- JoinResponse{
			Err:     err,
			Balance: cmd.balance,
		}
		return
	}

	if p, found := g.isExists(cmd.uid); found {
		cmd.resp <- JoinResponse{
			Err:     fmt.Errorf("player %s: %w", cmd.uid, ErrAlreadyExists),
			Seat:    p.Seat,
			Stack:   p.Stack,
			Balance: p.Balance,
		}
		return
	}

	seat, full := g.isFull()
	if full {
		cmd.resp <- JoinResponse{
			Err:     ErrTableFull,
			Balance: cmd.balance,
		}
		return
	}

	p := &player{
		PlayerSnapshot: &PlayerSnapshot{
			UserID:            cmd.uid,
			Cards:             nil,
			Seat:              seat + 1,
			Bet:               0,
			Stack:             g.startingStack,
			Balance:           cmd.balance - g.startingStack,
			State:             PlayerWaiting,
			HasCards:          false,
			IdleTimeRemaining: 0,
		},
		idleTimer:     nil,
		snapBroadcast: make(chan GameSnapshot, 1),
	}

	g.players[seat] = p

	if g.state == gameIdle && g.activePlayers() > 1 {
		g.state = gameRunning
		go g.sendCmd(startCmd{})
	}

	cmd.resp <- JoinResponse{
		Err:           nil,
		Seat:          seat + 1,
		Stack:         p.Stack,
		Balance:       p.Balance,
		SnapBroadcast: p.snapBroadcast,
	}

	g.sendSnapshot(g.takeSnapshot(PlayerJoinEvent))
}

func (g *Game) sendCmd(cmd cmd) {
	select {
	case <-g.finished:
	case g.cmdQue <- cmd:
	}
}

func (g *Game) sendSnapshot(snap GameSnapshot) {
	for _, p := range g.players {
		if p == nil {
			continue
		}
		s := snap.WithProtectExcept(p.UserID)
		// drain stale snapshot
		select {
		case <-p.snapBroadcast:
		default:
		}
		// send non-blocking
		select {
		case <-g.finished:
		case p.snapBroadcast <- s:
		default:
		}
	}
}

func (g *Game) takeSnapshot(e Event) GameSnapshot {
	var ps []PlayerSnapshot
	for _, p := range g.players {
		if p != nil {
			ps = append(ps, *p.PlayerSnapshot)
		}
	}

	snap := GameSnapshot{
		SessionID: g.id,
		Event:     e,
		Seq:       g.seq,
		Stage:     g.stage,
		Pot:       g.pot,
		Players:   ps,
		Board:     append([]model.Card(nil), g.board...),
	}
	g.seq++

	return snap
}

func (g *Game) isFull() (byte, bool) {
	for i, p := range g.players {
		if p == nil {
			return byte(i), false
		}
	}
	return 0, true
}

func (g *Game) isExists(uid string) (*player, bool) {
	var ret *player
	found := slices.ContainsFunc(g.players, func(p *player) bool {
		if p != nil && p.UserID == uid {
			ret = p
			return true
		} else {
			return false
		}
	})
	return ret, found
}

func (g *Game) activePlayers() byte {
	var ret byte
	for _, p := range g.players {
		if p != nil && p.State != PlayerIdle {
			ret++
		}
	}
	return ret
}
