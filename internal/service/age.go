package service

import "time"

// CalculateAge returns the number of whole years between dob and now.
// The year counter decrements when the birthday has not yet occurred in
// the current year; a Feb 29 birthday therefore completes on Mar 1 in
// non-leap years. Never returns a negative value.
func CalculateAge(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}
