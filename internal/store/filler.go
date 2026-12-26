package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/grubdrops/grubdrops/internal/gameslug"
	"github.com/grubdrops/grubdrops/internal/store/gen"
)

// fillerOffPrefix keys an account that mines only its own games in kv. The
// rest of the key is the account ID. Filler is on while no row exists. It is
// a kv row, not an accounts column, so this fork adds no migration that could
// collide with an upstream one.
const fillerOffPrefix = "filler_off:"

// FillerOn reports whether the account mines other games once its own have no
// live drop. On by default.
func FillerOn(ctx context.Context, q *gen.Queries, accountID string) (bool, error) {
	off, err := hasKV(ctx, q, fillerOffPrefix+accountID)
	return !off && err == nil, err
}

// SetFiller turns filler games on or off for the account.
func SetFiller(ctx context.Context, q *gen.Queries, accountID string, on bool) error {
	if on {
		return q.DeleteKV(ctx, fillerOffPrefix+accountID)
	}
	return q.UpsertSettingString(ctx, gen.UpsertSettingStringParams{Key: fillerOffPrefix + accountID, Value: []byte("1")})
}

// FillerGame reports whether the account may mine game as a filler: filler is
// on and the game is not hidden from Discover.
func FillerGame(ctx context.Context, q *gen.Queries, accountID, game string) (bool, error) {
	slug := gameslug.Slug(game)
	if slug == "" {
		return false, nil
	}
	if on, err := FillerOn(ctx, q, accountID); err != nil || !on {
		return false, err
	}
	hidden, err := hasKV(ctx, q, DiscoverHiddenPrefix+slug)
	return !hidden && err == nil, err
}

func hasKV(ctx context.Context, q *gen.Queries, key string) (bool, error) {
	_, err := q.GetSettingString(ctx, key)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
