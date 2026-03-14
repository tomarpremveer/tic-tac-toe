package models

import "time"

type Status int

const (
	WAITING Status = iota + 1
	ACTIVE
	FINISHED
)

type Games struct {
	ID        string `json:"id"`
	PlayerX   string `json:"player_x"`
	PlayerY   string `json:"player_y"`
	Status    Status `json:"status"`
	Winner    string `json:"winner"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string `json:"created_by"`
	CurrentPlayer string `json:"current_player"`
	Board []string `json:"board"`

}


func (s Status) String () string {
	switch s {
	case WAITING:
		return "WAITING"
	case ACTIVE:
		return "ACTIVE"
	case FINISHED:
		return  "FINISHED"
	default:
		return "UNKNOWN"
	}
}
