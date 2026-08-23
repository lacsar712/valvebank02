package valve

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("valvebank retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// Wrap both the cause (err) and the retryable sentinel so the cause
	// survives the valve-wrap boundary and errors.Is can still reach the
	// sentinel through any further %w layers added upstream.
	return fmt.Errorf("%s: %w: %w", op, err, ErrRetryable)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
