package toggl

// ErrTimeEntryAlreadyStopped is the error the API returns for stopping a time entry that is already stopped.
var ErrTimeEntryAlreadyStopped = new(APIErrorString("Time entry already stopped"))

// Error is the message as the API sent it.
func (s *APIErrorString) Error() string {
	return string(*s)
}

// Is reports whether err is an *APIErrorString with the same message, so that errors.Is finds
// ErrTimeEntryAlreadyStopped in an error the API returned.
func (s *APIErrorString) Is(err error) bool {
	e, ok := err.(*APIErrorString)
	if !ok {
		return false
	}

	if s == nil || e == nil {
		return s == e // pointer identity: nil==nil → true, else false
	}

	return *s == *e
}
