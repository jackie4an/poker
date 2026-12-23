package game

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/jackie4an/poker/internal/app/apperr"
)

const (
	minSeats = 2
	maxSeats = 9
)

var (
	bigBlindOpts = []int{
		10,
		20,
		50,
		100,
		200,
		400,
		1000,
		2000,
		4000,
		10_000,
		20_000,
		40_000,
		100_000,
		200_000,
		400_000,
		1_000_000,
		2_000_000,
	}
	bigBlindOptsMsg = sync.OnceValue(func() string {
		s := make([]string, len(bigBlindOpts))
		for i, bb := range bigBlindOpts {
			s[i] = strconv.Itoa(bb)
		}
		return "[ " + strings.Join(s, ", ") + " ]"
	})
)

func validateSeats(v *apperr.ValidationError, seats byte) {
	if seats < minSeats || seats > maxSeats {
		msg := fmt.Sprintf("must be between %d and %d", minSeats, maxSeats)
		v.Add("seats", msg)
	}
}

func validateBigBlind(v *apperr.ValidationError, bigBlind int) {
	if _, found := slices.BinarySearch(bigBlindOpts, bigBlind); !found {
		v.Add("big_blind", "must be one of "+bigBlindOptsMsg())
	}
}

func validateBalance(v *apperr.ValidationError, startingStack, balance int64) {
	if balance < startingStack {
		v.Add("balance", "must be at least "+strconv.FormatInt(startingStack, 10))
	}
}
