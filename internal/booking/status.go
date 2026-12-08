// Package booking holds the reservation rules for organisations (events): one evening,
// every booked table held for the whole event. phone.go and status.go are pure.
package booking

type Status string

const (
	StatusOption    Status = "option"    // request taken, deposit not yet received
	StatusConfirmed Status = "confirmed" // deposit received / final
	StatusCancelled Status = "cancelled"
)

// transitions lists every allowed change. Cancelled is final: re-booking means a new
// reservation, which re-checks the tables.
var transitions = map[Status][]Status{
	StatusOption:    {StatusConfirmed, StatusCancelled},
	StatusConfirmed: {StatusOption, StatusCancelled},
}

func (s Status) Valid() bool {
	return s == StatusOption || s == StatusConfirmed || s == StatusCancelled
}

// Active reports whether a reservation in this status holds its tables.
func (s Status) Active() bool { return s == StatusOption || s == StatusConfirmed }

func CanTransition(from, to Status) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}
