package model

import "fmt"

type NotRegisteredError struct {
	ID string
}

func (e *NotRegisteredError) Error() string {
	return fmt.Sprintf("source %q is not registered", e.ID)
}

type SwitchFailureError struct {
	ID    string
	Cause error
}

func (e *SwitchFailureError) Error() string {
	return fmt.Sprintf("switch source %q failed: %v", e.ID, e.Cause)
}

func (e *SwitchFailureError) Unwrap() error {
	return e.Cause
}

type WritebackError struct {
	ID    string
	Cause error
}

func (e *WritebackError) Error() string {
	return fmt.Sprintf("write back source %q failed: %v", e.ID, e.Cause)
}

func (e *WritebackError) Unwrap() error {
	return e.Cause
}
