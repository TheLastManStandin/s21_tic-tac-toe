package tests_test

import (
	"math"
	"net/http"
	"strconv"
	"testing"
)

const leaderboardPath = "/game/leaderboard"

func TestLeaderboardAccess(t *testing.T) {
	t.Run("requires_access_token", func(t *testing.T) {
		client := newAPIClient(t)
		client.request(t, http.MethodGet, leaderboardPath+"?limit=1", nil, http.StatusUnauthorized)
	})
	t.Run("rejects_invalid_limit", func(t *testing.T) {
		client := newAuthenticatedClient(t)
		for _, query := range []string{"", "?limit=0", "?limit=-1", "?limit=abc", "?limit=1.5"} {
			client.request(t, http.MethodGet, leaderboardPath+query, nil, http.StatusBadRequest)
		}
	})
}

func TestLeaderboardRanking(t *testing.T) {
	first := newAuthenticatedClient(t)
	second := newAuthenticatedClient(t)
	unbeaten := newAuthenticatedClient(t)
	loser := newAuthenticatedClient(t)
	idle := newAuthenticatedClient(t)

	playGame := func(owner, guest *apiClient, moves []turnRequest) {
		t.Helper()
		id := owner.createGame(t, false)
		guest.joinGame(t, id)
		players := [2]*apiClient{owner, guest}
		for i, move := range moves {
			players[i%2].makeTurn(t, id, move.X, move.Y)
		}
	}
	firstWin := []turnRequest{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {0, 2}}
	secondWin := []turnRequest{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {2, 2}, {1, 2}}
	draw := []turnRequest{{0, 0}, {0, 1}, {0, 2}, {1, 1}, {1, 0}, {1, 2}, {2, 1}, {2, 0}, {2, 2}}
	playGame(first, second, firstWin)
	playGame(first, second, secondWin)
	playGame(first, second, secondWin)
	playGame(first, second, draw)
	playGame(unbeaten, loser, firstWin)
	idle.joinGame(t, first.createGame(t, false))

	type entry struct {
		UUID     string   `json:"uuid"`
		Username string   `json:"username"`
		WinRatio *float64 `json:"winRatio"`
	}
	getLeaderboard := func(limit int) []entry {
		t.Helper()
		var entries []entry
		decodeJSON(t, idle.request(t, http.MethodGet, leaderboardPath+"?limit="+strconv.Itoa(limit), nil), &entries)
		return entries
	}

	entries := getLeaderboard(1000)
	byID := make(map[string]entry, len(entries))
	for i, item := range entries {
		if _, exists := byID[item.UUID]; exists {
			t.Errorf("игрок %s встретился в рейтинге несколько раз", item.UUID)
		}
		byID[item.UUID] = item
		if i > 0 && leaderboardScore(entries[i-1].WinRatio) < leaderboardScore(item.WinRatio) {
			t.Errorf("нарушен порядок рейтинга на позиции %d", i+1)
		}
	}
	if _, exists := byID[idle.userID]; exists {
		t.Error("игрок без завершённых игр попал в рейтинг")
	}
	for _, tc := range []struct {
		player *apiClient
		want   float64
	}{
		{first, 1.0 / 3.0}, // Одна победа, два поражения, одна ничья.
		{second, 1},        // Две победы, одно поражение, одна ничья.
		{unbeaten, math.Inf(1)},
		{loser, 0},
	} {
		item, exists := byID[tc.player.userID]
		if !exists || item.Username != tc.player.username {
			t.Errorf("игрок %s отсутствует в рейтинге или указан с неверным логином", tc.player.userID)
			continue
		}
		if got := leaderboardScore(item.WinRatio); got != tc.want {
			t.Errorf("коэффициент игрока %s = %g, ожидалось %g", tc.player.userID, got, tc.want)
		}
	}
	if top := getLeaderboard(1); len(top) != 1 || len(entries) == 0 || top[0].UUID != entries[0].UUID {
		t.Error("limit=1 должен вернуть только первого игрока из рейтинга")
	}
}

func leaderboardScore(ratio *float64) float64 {
	if ratio == nil {
		return math.Inf(1)
	}
	return *ratio
}
