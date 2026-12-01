package domain

import (
	"context"
	"net/http"
)

type GameInstance struct {
	Table            [3][3]int
	State            GameState
	UUID             string
	Minimax          bool
	FirstPlayerUUID  string
	SecondPlayerUUID string
}

type LeaderboardEntry struct {
	UserUUID string
	Username string
	WinRatio *float64 // nil when the player has wins and no losses or draws.
}

type GameState int32

const (
	WaitingForPlayers GameState = iota
	FirstPlayerTurn
	SecondPlayerTurn
	FirstPlayerWon
	SecondPlayerWon
	Draw
)

type UserInstance struct {
	Username string
	Password string
	UUID     string
}

type JwtRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type JwtResponse struct {
	Type         string `json:"type"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type JwtRefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type AuthService interface {
	Login(r *http.Request) (any, error)
	AuthenticateAccessToken(ctx context.Context, token string) (string, error)
	Refresh(r *http.Request) (any, error)
}
