package models

import "time"

// User is the domain representation of a row in the users table.
type User struct {
	ID   int32
	Name string
	DOB  time.Time
}

type CreateUserRequest struct {
	Name string `json:"name" validate:"required,max=255"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,max=255"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UserResponse is returned by create and update, which do not include age.
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
}

// UserWithAgeResponse is returned by get and list, with age computed
// dynamically from dob.
type UserWithAgeResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
