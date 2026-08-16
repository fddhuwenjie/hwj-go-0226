package roster

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type Service struct {
	mu          sync.RWMutex
	employees   map[string]Employee
	shifts      map[string]Shift
	assignments map[string][]Assignment
	swaps       map[string]SwapRequest
	nextSwap    uint64
	minRest     time.Duration
}

func NewService(minRest time.Duration) *Service {
	if minRest <= 0 {
		minRest = DefaultMinRest
	}
	return &Service{
		employees:   make(map[string]Employee),
		shifts:      make(map[string]Shift),
		assignments: make(map[string][]Assignment),
		swaps:       make(map[string]SwapRequest),
		minRest:     minRest,
	}
}

func (s *Service) AddEmployee(employee Employee) error {
	normalized, err := normalizeEmployee(employee)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.employees[normalized.ID]; exists {
		return fmt.Errorf("%w: employee %q", ErrAlreadyExists, normalized.ID)
	}
	s.employees[normalized.ID] = normalized
	return nil
}

func (s *Service) AddShift(shift Shift) error {
	normalized, err := normalizeShift(shift)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.shifts[normalized.ID]; exists {
		return fmt.Errorf("%w: shift %q", ErrAlreadyExists, normalized.ID)
	}
	s.shifts[normalized.ID] = normalized
	return nil
}

func (s *Service) Generate(shiftIDs []string) ([]Assignment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ids, err := s.normalizeShiftIDs(shiftIDs)
	if err != nil {
		return nil, err
	}
	candidate := cloneAssignments(s.assignments)
	for _, id := range ids {
		delete(candidate, id)
	}

	type slot struct {
		shiftID string
		role    string
	}
	var slots []slot
	for _, shiftID := range ids {
		shift := s.shifts[shiftID]
		roles := sortedNeedRoles(shift.Needs)
		for _, role := range roles {
			for i := 0; i < shift.Needs[role]; i++ {
				slots = append(slots, slot{shiftID: shiftID, role: role})
			}
		}
	}
	employeeIDs := make([]string, 0, len(s.employees))
	for id := range s.employees {
		employeeIDs = append(employeeIDs, id)
	}
	sort.Strings(employeeIDs)

	var fill func(int) bool
	fill = func(index int) bool {
		if index == len(slots) {
			return true
		}
		current := slots[index]
		for _, employeeID := range employeeIDs {
			assignment := Assignment{ShiftID: current.shiftID, Role: current.role, EmployeeID: employeeID}
			candidate[current.shiftID] = append(candidate[current.shiftID], assignment)
			if s.validateAssignments(candidate, false) == nil && fill(index+1) {
				return true
			}
			candidate[current.shiftID] = candidate[current.shiftID][:len(candidate[current.shiftID])-1]
		}
		return false
	}
	if !fill(0) {
		return nil, fmt.Errorf("%w: no feasible assignment for selected shifts", ErrConstraint)
	}
	if err := s.validateAssignments(candidate, true); err != nil {
		return nil, err
	}
	s.assignments = candidate
	return assignmentsFor(ids, candidate), nil
}

func (s *Service) BatchReplace(replacements []Replacement) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(replacements) == 0 {
		return fmt.Errorf("%w: replacements are empty", ErrInvalidInput)
	}
	candidate := cloneAssignments(s.assignments)
	seen := make(map[string]struct{}, len(replacements))
	for _, replacement := range replacements {
		shiftID := strings.TrimSpace(replacement.ShiftID)
		if _, ok := s.shifts[shiftID]; !ok {
			return fmt.Errorf("%w: shift %q", ErrNotFound, shiftID)
		}
		if _, duplicate := seen[shiftID]; duplicate {
			return fmt.Errorf("%w: duplicate replacement for shift %q", ErrInvalidInput, shiftID)
		}
		seen[shiftID] = struct{}{}
		candidate[shiftID] = cloneAssignmentSlice(replacement.Assignments)
		for i := range candidate[shiftID] {
			candidate[shiftID][i].ShiftID = shiftID
			candidate[shiftID][i].Role = strings.TrimSpace(candidate[shiftID][i].Role)
			candidate[shiftID][i].EmployeeID = strings.TrimSpace(candidate[shiftID][i].EmployeeID)
		}
	}
	s.assignments = candidate
	if err := s.validateAssignments(s.assignments, true); err != nil {
		return err
	}
	return nil
}

func (s *Service) RequestSwap(requesterID, offeredShiftID, counterpartyID, requestedShiftID string) (SwapRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	requesterID = strings.TrimSpace(requesterID)
	offeredShiftID = strings.TrimSpace(offeredShiftID)
	counterpartyID = strings.TrimSpace(counterpartyID)
	requestedShiftID = strings.TrimSpace(requestedShiftID)
	if requesterID == counterpartyID || requesterID == "" || counterpartyID == "" || offeredShiftID == requestedShiftID {
		return SwapRequest{}, fmt.Errorf("%w: invalid swap endpoints", ErrInvalidInput)
	}
	if assignmentIndex(s.assignments[offeredShiftID], requesterID) < 0 || assignmentIndex(s.assignments[requestedShiftID], counterpartyID) < 0 {
		return SwapRequest{}, ErrAssignmentMissing
	}
	s.nextSwap++
	request := SwapRequest{
		ID:               fmt.Sprintf("swap-%06d", s.nextSwap),
		RequesterID:      requesterID,
		OfferedShiftID:   offeredShiftID,
		CounterpartyID:   counterpartyID,
		RequestedShiftID: requestedShiftID,
		Status:           SwapPending,
	}
	s.swaps[request.ID] = request
	return request, nil
}

func (s *Service) DecideSwap(id string, approve bool) (SwapRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	request, ok := s.swaps[strings.TrimSpace(id)]
	if !ok {
		return SwapRequest{}, fmt.Errorf("%w: swap %q", ErrNotFound, id)
	}
	if request.Status != SwapPending {
		return SwapRequest{}, ErrSwapState
	}
	if !approve {
		request.Status = SwapRejected
		s.swaps[request.ID] = request
		return request, nil
	}

	candidate := cloneAssignments(s.assignments)
	offeredIndex := assignmentIndex(candidate[request.OfferedShiftID], request.RequesterID)
	requestedIndex := assignmentIndex(candidate[request.RequestedShiftID], request.CounterpartyID)
	if offeredIndex < 0 || requestedIndex < 0 {
		return SwapRequest{}, ErrAssignmentMissing
	}
	candidate[request.OfferedShiftID][offeredIndex].EmployeeID = request.CounterpartyID
	candidate[request.RequestedShiftID][requestedIndex].EmployeeID = request.RequesterID
	if err := s.validateAssignments(candidate, true); err != nil {
		return SwapRequest{}, err
	}
	s.assignments = candidate
	request.Status = SwapApproved
	s.swaps[request.ID] = request
	return request, nil
}

func (s *Service) Snapshot() Schedule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := Schedule{}
	for _, employee := range s.employees {
		snapshot.Employees = append(snapshot.Employees, cloneEmployee(employee))
	}
	for _, shift := range s.shifts {
		snapshot.Shifts = append(snapshot.Shifts, cloneShift(shift))
	}
	for _, assignments := range s.assignments {
		snapshot.Assignments = append(snapshot.Assignments, cloneAssignmentSlice(assignments)...)
	}
	for _, swap := range s.swaps {
		snapshot.Swaps = append(snapshot.Swaps, swap)
	}
	sort.Slice(snapshot.Employees, func(i, j int) bool { return snapshot.Employees[i].ID < snapshot.Employees[j].ID })
	sort.Slice(snapshot.Shifts, func(i, j int) bool {
		if snapshot.Shifts[i].Start.Equal(snapshot.Shifts[j].Start) {
			return snapshot.Shifts[i].ID < snapshot.Shifts[j].ID
		}
		return snapshot.Shifts[i].Start.Before(snapshot.Shifts[j].Start)
	})
	sort.Slice(snapshot.Assignments, func(i, j int) bool {
		a, b := snapshot.Assignments[i], snapshot.Assignments[j]
		if a.ShiftID != b.ShiftID {
			return a.ShiftID < b.ShiftID
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return a.EmployeeID < b.EmployeeID
	})
	sort.Slice(snapshot.Swaps, func(i, j int) bool { return snapshot.Swaps[i].ID < snapshot.Swaps[j].ID })
	return snapshot
}

func (s *Service) normalizeShiftIDs(shiftIDs []string) ([]string, error) {
	if len(shiftIDs) == 0 {
		return nil, fmt.Errorf("%w: shift_ids are empty", ErrInvalidInput)
	}
	seen := make(map[string]struct{}, len(shiftIDs))
	ids := make([]string, 0, len(shiftIDs))
	for _, raw := range shiftIDs {
		id := strings.TrimSpace(raw)
		if _, ok := s.shifts[id]; !ok {
			return nil, fmt.Errorf("%w: shift %q", ErrNotFound, id)
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := s.shifts[ids[i]], s.shifts[ids[j]]
		if a.Start.Equal(b.Start) {
			return a.ID < b.ID
		}
		return a.Start.Before(b.Start)
	})
	return ids, nil
}

func (s *Service) validateAssignments(assignments map[string][]Assignment, requireCoverage bool) error {
	byEmployee := make(map[string][]Shift)
	weekly := make(map[string]map[time.Time]int)
	for shiftID, shiftAssignments := range assignments {
		shift, ok := s.shifts[shiftID]
		if !ok {
			return fmt.Errorf("%w: shift %q", ErrNotFound, shiftID)
		}
		roleCounts := make(map[string]int)
		seenEmployees := make(map[string]struct{})
		for _, assignment := range shiftAssignments {
			employee, exists := s.employees[assignment.EmployeeID]
			if !exists {
				return fmt.Errorf("%w: employee %q", ErrNotFound, assignment.EmployeeID)
			}
			if assignment.ShiftID != shiftID || shift.Needs[assignment.Role] <= 0 {
				return fmt.Errorf("%w: invalid role assignment", ErrConstraint)
			}
			if _, duplicate := seenEmployees[employee.ID]; duplicate {
				return fmt.Errorf("%w: employee %q assigned twice to shift %q", ErrConstraint, employee.ID, shiftID)
			}
			seenEmployees[employee.ID] = struct{}{}
			if !hasSkill(employee, assignment.Role) || !isAvailable(employee, shift) {
				return fmt.Errorf("%w: employee %q cannot cover %q", ErrConstraint, employee.ID, assignment.Role)
			}
			roleCounts[assignment.Role]++
			if roleCounts[assignment.Role] > shift.Needs[assignment.Role] {
				return fmt.Errorf("%w: too many %q assignments for shift %q", ErrConstraint, assignment.Role, shiftID)
			}
			byEmployee[employee.ID] = append(byEmployee[employee.ID], shift)
			if weekly[employee.ID] == nil {
				weekly[employee.ID] = make(map[time.Time]int)
			}
			for week, minutes := range splitWeeklyMinutes(shift.Start, shift.End) {
				weekly[employee.ID][week] += minutes
				if weekly[employee.ID][week] > employee.MaxWeeklyMinutes {
					return fmt.Errorf("%w: employee %q exceeds weekly minutes", ErrConstraint, employee.ID)
				}
			}
		}
		if requireCoverage {
			for role, need := range shift.Needs {
				if roleCounts[role] != need {
					return fmt.Errorf("%w: shift %q role %q needs %d, has %d", ErrCoverage, shiftID, role, need, roleCounts[role])
				}
			}
		}
	}
	for employeeID, shifts := range byEmployee {
		sort.Slice(shifts, func(i, j int) bool { return shifts[i].Start.Before(shifts[j].Start) })
		for i := 1; i < len(shifts); i++ {
			if shifts[i].Start.Before(shifts[i-1].End.Add(s.minRest)) {
				return fmt.Errorf("%w: employee %q lacks minimum rest", ErrConstraint, employeeID)
			}
		}
	}
	return nil
}

func normalizeEmployee(employee Employee) (Employee, error) {
	employee.ID = strings.TrimSpace(employee.ID)
	if employee.ID == "" || employee.MaxWeeklyMinutes <= 0 || len(employee.Skills) == 0 || len(employee.Availability) == 0 {
		return Employee{}, fmt.Errorf("%w: employee fields", ErrInvalidInput)
	}
	skillSet := make(map[string]struct{}, len(employee.Skills))
	rawSkills := append([]string(nil), employee.Skills...)
	employee.Skills = make([]string, 0, len(rawSkills))
	for _, raw := range rawSkills {
		skill := strings.TrimSpace(raw)
		if skill == "" {
			return Employee{}, fmt.Errorf("%w: empty skill", ErrInvalidInput)
		}
		if _, duplicate := skillSet[skill]; !duplicate {
			skillSet[skill] = struct{}{}
			employee.Skills = append(employee.Skills, skill)
		}
	}
	sort.Strings(employee.Skills)
	for _, window := range employee.Availability {
		if window.Start.IsZero() || !window.End.After(window.Start) {
			return Employee{}, fmt.Errorf("%w: availability window", ErrInvalidInput)
		}
	}
	sort.Slice(employee.Availability, func(i, j int) bool { return employee.Availability[i].Start.Before(employee.Availability[j].Start) })
	return cloneEmployee(employee), nil
}

func normalizeShift(shift Shift) (Shift, error) {
	shift.ID = strings.TrimSpace(shift.ID)
	if shift.ID == "" || shift.Start.IsZero() || !shift.End.After(shift.Start) || len(shift.Needs) == 0 {
		return Shift{}, fmt.Errorf("%w: shift fields", ErrInvalidInput)
	}
	if !minuteAligned(shift.Start) || !minuteAligned(shift.End) {
		return Shift{}, fmt.Errorf("%w: shift times must align to whole minutes", ErrInvalidInput)
	}
	for role, count := range shift.Needs {
		if strings.TrimSpace(role) != role || role == "" || count <= 0 {
			return Shift{}, fmt.Errorf("%w: role requirement", ErrInvalidInput)
		}
	}
	return cloneShift(shift), nil
}

func minuteAligned(value time.Time) bool {
	return value.Second() == 0 && value.Nanosecond() == 0
}

func hasSkill(employee Employee, role string) bool {
	index := sort.SearchStrings(employee.Skills, role)
	return index < len(employee.Skills) && employee.Skills[index] == role
}

func isAvailable(employee Employee, shift Shift) bool {
	for _, window := range employee.Availability {
		if !shift.Start.Before(window.Start) && !shift.End.After(window.End) {
			return true
		}
	}
	return false
}

func splitWeeklyMinutes(start, end time.Time) map[time.Time]int {
	result := make(map[time.Time]int)
	cursor := start.UTC()
	end = end.UTC()
	for cursor.Before(end) {
		week := weekStart(cursor)
		next := week.AddDate(0, 0, 7)
		segmentEnd := end
		if next.Before(segmentEnd) {
			segmentEnd = next
		}
		result[week] += int(segmentEnd.Sub(cursor) / time.Minute)
		cursor = segmentEnd
	}
	return result
}

func weekStart(value time.Time) time.Time {
	value = value.UTC()
	dayStart := time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
	daysSinceMonday := (int(dayStart.Weekday()) + 6) % 7
	return dayStart.AddDate(0, 0, -daysSinceMonday)
}

func sortedNeedRoles(needs map[string]int) []string {
	roles := make([]string, 0, len(needs))
	for role := range needs {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return roles
}

func assignmentsFor(ids []string, all map[string][]Assignment) []Assignment {
	var result []Assignment
	for _, id := range ids {
		result = append(result, cloneAssignmentSlice(all[id])...)
	}
	return result
}

func assignmentIndex(assignments []Assignment, employeeID string) int {
	for i, assignment := range assignments {
		if assignment.EmployeeID == employeeID {
			return i
		}
	}
	return -1
}

func cloneAssignments(source map[string][]Assignment) map[string][]Assignment {
	result := make(map[string][]Assignment, len(source))
	for shiftID, assignments := range source {
		result[shiftID] = cloneAssignmentSlice(assignments)
	}
	return result
}

func cloneAssignmentSlice(source []Assignment) []Assignment {
	return append([]Assignment(nil), source...)
}

func cloneEmployee(source Employee) Employee {
	source.Skills = append([]string(nil), source.Skills...)
	source.Availability = append([]Window(nil), source.Availability...)
	return source
}

func cloneShift(source Shift) Shift {
	needs := make(map[string]int, len(source.Needs))
	for role, count := range source.Needs {
		needs[role] = count
	}
	source.Needs = needs
	return source
}

func IsConstraint(err error) bool {
	return errors.Is(err, ErrConstraint) || errors.Is(err, ErrCoverage)
}
