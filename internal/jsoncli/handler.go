package jsoncli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/huwenjie/hwj-go-0226/internal/roster"
)

type Handler struct {
	service *roster.Service
}

type Request struct {
	Action           string               `json:"action"`
	Employee         *roster.Employee     `json:"employee,omitempty"`
	Shift            *roster.Shift        `json:"shift,omitempty"`
	ShiftIDs         []string             `json:"shift_ids,omitempty"`
	Replacements     []roster.Replacement `json:"replacements,omitempty"`
	RequesterID      string               `json:"requester_id,omitempty"`
	OfferedShiftID   string               `json:"offered_shift_id,omitempty"`
	CounterpartyID   string               `json:"counterparty_id,omitempty"`
	RequestedShiftID string               `json:"requested_shift_id,omitempty"`
	SwapID           string               `json:"swap_id,omitempty"`
	Approve          *bool                `json:"approve,omitempty"`
}

type Response struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Code  string `json:"code,omitempty"`
}

func NewHandler(service *roster.Service) *Handler {
	return &Handler{service: service}
}

func NewDefaultHandler() *Handler {
	return NewHandler(roster.NewService(roster.DefaultMinRest))
}

func (h *Handler) Handle(line []byte) Response {
	request, err := decodeRequest(line)
	if err != nil {
		return failure(err)
	}
	request.Action = strings.TrimSpace(request.Action)
	switch request.Action {
	case "add_employee":
		if request.Employee == nil {
			return failure(fmt.Errorf("%w: employee is required", roster.ErrInvalidInput))
		}
		if err := h.service.AddEmployee(*request.Employee); err != nil {
			return failure(err)
		}
		return Response{OK: true, Data: request.Employee}
	case "add_shift":
		if request.Shift == nil {
			return failure(fmt.Errorf("%w: shift is required", roster.ErrInvalidInput))
		}
		if err := h.service.AddShift(*request.Shift); err != nil {
			return failure(err)
		}
		return Response{OK: true, Data: request.Shift}
	case "generate":
		assignments, err := h.service.Generate(request.ShiftIDs)
		if err != nil {
			return failure(err)
		}
		return Response{OK: true, Data: assignments}
	case "batch_adjust":
		if err := h.service.BatchReplace(request.Replacements); err != nil {
			return failure(err)
		}
		return Response{OK: true, Data: h.service.Snapshot().Assignments}
	case "request_swap":
		swap, err := h.service.RequestSwap(request.RequesterID, request.OfferedShiftID, request.CounterpartyID, request.RequestedShiftID)
		if err != nil {
			return failure(err)
		}
		return Response{OK: true, Data: swap}
	case "decide_swap":
		if request.Approve == nil {
			return failure(fmt.Errorf("%w: approve is required", roster.ErrInvalidInput))
		}
		swap, err := h.service.DecideSwap(request.SwapID, *request.Approve)
		if err != nil {
			return failure(err)
		}
		return Response{OK: true, Data: swap}
	case "snapshot":
		return Response{OK: true, Data: h.service.Snapshot()}
	default:
		return failure(fmt.Errorf("%w: unknown action %q", roster.ErrInvalidInput, request.Action))
	}
}

func decodeRequest(line []byte) (Request, error) {
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	var request Request
	if err := decoder.Decode(&request); err != nil {
		return Request{}, fmt.Errorf("%w: invalid JSON: %v", roster.ErrInvalidInput, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return Request{}, fmt.Errorf("%w: multiple JSON values", roster.ErrInvalidInput)
		}
		return Request{}, fmt.Errorf("%w: trailing JSON: %v", roster.ErrInvalidInput, err)
	}
	if strings.TrimSpace(request.Action) == "" {
		return Request{}, fmt.Errorf("%w: action is required", roster.ErrInvalidInput)
	}
	return request, nil
}

func failure(err error) Response {
	code := "internal"
	switch {
	case errors.Is(err, roster.ErrInvalidInput):
		code = "invalid_input"
	case errors.Is(err, roster.ErrAlreadyExists):
		code = "already_exists"
	case errors.Is(err, roster.ErrNotFound):
		code = "not_found"
	case errors.Is(err, roster.ErrAssignmentMissing):
		code = "assignment_missing"
	case errors.Is(err, roster.ErrSwapState):
		code = "swap_state"
	case roster.IsConstraint(err):
		code = "constraint_violation"
	}
	return Response{OK: false, Error: err.Error(), Code: code}
}

func ParseDuration(value string) (time.Duration, error) {
	return time.ParseDuration(value)
}
