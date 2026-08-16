package roster

import "time"

const DefaultMinRest = 11 * time.Hour

type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type Employee struct {
	ID               string   `json:"id"`
	Skills           []string `json:"skills"`
	Availability     []Window `json:"availability"`
	MaxWeeklyMinutes int      `json:"max_weekly_minutes"`
}

type Shift struct {
	ID    string         `json:"id"`
	Start time.Time      `json:"start"`
	End   time.Time      `json:"end"`
	Needs map[string]int `json:"needs"`
}

type Assignment struct {
	ShiftID    string `json:"shift_id"`
	Role       string `json:"role"`
	EmployeeID string `json:"employee_id"`
}

type Replacement struct {
	ShiftID     string       `json:"shift_id"`
	Assignments []Assignment `json:"assignments"`
}

type SwapStatus string

const (
	SwapPending  SwapStatus = "pending"
	SwapApproved SwapStatus = "approved"
	SwapRejected SwapStatus = "rejected"
)

type SwapRequest struct {
	ID               string     `json:"id"`
	RequesterID      string     `json:"requester_id"`
	OfferedShiftID   string     `json:"offered_shift_id"`
	CounterpartyID   string     `json:"counterparty_id"`
	RequestedShiftID string     `json:"requested_shift_id"`
	Status           SwapStatus `json:"status"`
}

type Schedule struct {
	Employees   []Employee    `json:"employees"`
	Shifts      []Shift       `json:"shifts"`
	Assignments []Assignment  `json:"assignments"`
	Swaps       []SwapRequest `json:"swaps"`
}
