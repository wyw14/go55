package flag

import "errors"

var ErrInvalid = errors.New("invalid rollout value")

func Validate(e RolloutRule) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
