package api

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/grubdrops/grubdrops/internal/store"
)

func TestAccounts_Filler(t *testing.T) {
	e, c := accountsEnv(t)
	id := e.createAccount("twitch", "Alpha")
	ctx := context.Background()
	_, tok := e.session()
	listed := func() bool {
		t.Helper()
		_, body := e.do("GET", "/api/accounts", "", nil)
		var list []map[string]any
		unmarshal(t, body, &list)
		require.Len(t, list, 1)
		return list[0]["filler"].(bool)
	}
	mines := func(game string) bool {
		t.Helper()
		ok, err := store.FillerGame(ctx, e.s.d.Q, id, game)
		require.NoError(t, err)
		return ok
	}
	assert.True(t, listed(), "on by default")
	assert.True(t, mines("Albion Online"))
	assert.False(t, mines(""))
	require.NoError(t, store.SetDiscoverHidden(ctx, e.s.d.Q, "marbles-on-stream", "Marbles on Stream", true))
	assert.False(t, mines("Marbles on Stream"), "hidden on Discover")

	before := len(c.changedList())
	resp, b := e.do("PUT", "/api/accounts/"+id+"/filler", tok, map[string]bool{"filler": false})
	require.Equal(t, 204, resp.StatusCode, string(b))
	assert.False(t, listed())
	assert.False(t, mines("Albion Online"))
	assert.Equal(t, []string{id}, c.changedList()[before:], "the runner is rebuilt")

	resp, _ = e.do("PUT", "/api/accounts/"+id+"/filler", tok, map[string]bool{"filler": true})
	require.Equal(t, 204, resp.StatusCode)
	assert.True(t, listed())
	resp, _ = e.do("PUT", "/api/accounts/"+id+"/filler", tok, map[string]any{})
	assert.Equal(t, 400, resp.StatusCode)
	resp, _ = e.do("PUT", "/api/accounts/nope/filler", tok, map[string]bool{"filler": true})
	assert.Equal(t, 404, resp.StatusCode)
}
