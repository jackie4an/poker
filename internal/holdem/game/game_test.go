package game

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackie4an/poker/internal/app/apperr"
)

func newGame(t *testing.T, seats byte, bb int) *Game {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())

	g, err := New(ctx, seats, bb)
	if err != nil {
		t.Fatalf("New game: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- g.Run()
	}()

	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("Run() error = %v, want context.Canceled", err)
			}
		case <-time.After(time.Second):
			t.Error("game did not stop after context cancellation")
		}
	})

	return g
}

func TestJoin(t *testing.T) {
	tests := []struct {
		name          string
		seats         byte
		userID        string
		balance       int64
		prepare       func(t *testing.T, g *Game)
		wantResponse  JoinResponse
		wantBroadcast bool
		checkPlayer   bool
	}{
		{
			name:    "success",
			seats:   6,
			userID:  "user-1",
			balance: 1500,
			wantResponse: JoinResponse{
				Seat:    1,
				Stack:   1000,
				Balance: 500,
			},
			wantBroadcast: true,
			checkPlayer:   true,
		},
		{
			name:    "insufficient balance",
			seats:   6,
			userID:  "user-1",
			balance: 999,
			wantResponse: JoinResponse{
				Err: &apperr.ValidationError{
					Fields: map[string]string{
						"balance": "must be at least 1000",
					},
				},
				Balance: 999,
			},
		},
		{
			name:    "already exists",
			seats:   6,
			userID:  "user-1",
			balance: 1800,
			prepare: func(t *testing.T, g *Game) {
				t.Helper()
				resp := g.Join(t.Context(), "user-1", 1500)
				if resp.Err != nil {
					t.Fatalf("initial Join() error = %v", resp.Err)
				}
			},
			wantResponse: JoinResponse{
				Err:     ErrAlreadyExists,
				Seat:    1,
				Stack:   1000,
				Balance: 500,
			},
			checkPlayer: true,
		},
		{
			name:    "table full",
			seats:   2,
			userID:  "user-3",
			balance: 2000,
			prepare: func(t *testing.T, g *Game) {
				t.Helper()
				resp := g.Join(t.Context(), "user-1", 1500)
				if resp.Err != nil {
					t.Fatalf("initial Join() error = %v", resp.Err)
				}
				resp = g.Join(t.Context(), "user-2", 1800)
				if resp.Err != nil {
					t.Fatalf("second Join() error = %v", resp.Err)
				}
			},
			wantResponse: JoinResponse{
				Err:     ErrTableFull,
				Balance: 2000,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newGame(t, tt.seats, 10)
			if tt.prepare != nil {
				tt.prepare(t, g)
			}

			resp := g.Join(t.Context(), tt.userID, tt.balance)

			// Error
			if wantErr, ok := errors.AsType[*apperr.ValidationError](tt.wantResponse.Err); ok {
				if gotErr, ok2 := errors.AsType[*apperr.ValidationError](resp.Err); !ok2 {
					t.Fatalf("Join() error = %v, want %v", resp.Err, wantErr)
				} else {
					if gotErr.Error() != wantErr.Error() {
						t.Fatalf(
							"Join() error message = %q, want %q",
							gotErr.Error(),
							wantErr.Error(),
						)
					}
				}
			} else {
				if !errors.Is(resp.Err, tt.wantResponse.Err) {
					t.Fatalf("Join() error = %v, want %v", resp.Err, tt.wantResponse.Err)
				}
			}

			// Balance
			if tt.wantResponse.Balance != resp.Balance {
				t.Errorf("Balance = %d, want %d", resp.Balance, tt.wantResponse.Balance)
			}

			// Player info
			if tt.checkPlayer {
				if tt.wantResponse.Seat != resp.Seat {
					t.Errorf("Seat = %d, want %d", resp.Seat, tt.wantResponse.Seat)
				}
				if tt.wantResponse.Stack != resp.Stack {
					t.Errorf("Stack = %d, want %d", resp.Stack, tt.wantResponse.Stack)
				}
			}

			// Channel
			if tt.wantBroadcast && resp.SnapBroadcast == nil {
				t.Fatal("SnapBroadcast is nil, want non-nil")
			}
			if !tt.wantBroadcast && resp.SnapBroadcast != nil {
				t.Fatal("SnapBroadcast is not nil, want nil")
			}

			// Listen broadcast
			if resp.SnapBroadcast != nil {
				select {
				case snap := <-resp.SnapBroadcast:
					if snap.Event != PlayerJoinEvent {
						t.Errorf("snapshot Event = %v, want %v", snap.Event, PlayerJoinEvent)
					}
					if len(snap.Players) != 1 {
						t.Fatalf("snapshot contains %d players, want 1", len(snap.Players))
					}
					if snap.Players[0].UserID != tt.userID {
						t.Errorf(
							"snapshot player UserID = %q, want %q",
							snap.Players[0].UserID,
							tt.userID,
						)
					}

				case <-time.After(time.Second):
					t.Fatal("timeout waiting for player snapshot")
				}
			}
		})
	}
}
