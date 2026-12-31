package efris

import (
	"context"
	"errors"
	"fmt"
	"net"
)

// TransportError is a failure to complete the HTTP exchange: dial errors,
// timeouts, cancelled contexts, and non-success HTTP status codes.
type TransportError struct {
	Op         string
	StatusCode int
	Err        error
}

func (e *TransportError) Error() string {
	if e == nil {
		return "efris: transport error"
	}
	switch {
	case e.StatusCode > 0 && e.Err != nil:
		return fmt.Sprintf("efris: %s: HTTP %d: %v", e.Op, e.StatusCode, e.Err)
	case e.StatusCode > 0:
		return fmt.Sprintf("efris: %s: HTTP %d", e.Op, e.StatusCode)
	case e.Err != nil:
		return fmt.Sprintf("efris: %s: %v", e.Op, e.Err)
	default:
		return fmt.Sprintf("efris: %s: transport error", e.Op)
	}
}

func (e *TransportError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Timeout reports whether the transport failure was a timeout.
func (e *TransportError) Timeout() bool {
	if e == nil {
		return false
	}
	var netErr net.Error
	if errors.As(e.Err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(e.Err, context.DeadlineExceeded)
}

// ReturnError is a URA business result whose returnCode is not "00".
type ReturnError struct {
	InterfaceCode string
	Code          string
	Message       string
}

func (e *ReturnError) Error() string {
	if e == nil {
		return "efris: return error"
	}
	if e.InterfaceCode == "" {
		return fmt.Sprintf("efris: return code %s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("efris: %s return code %s: %s", e.InterfaceCode, e.Code, e.Message)
}

// ProtocolError is a malformed envelope, codec failure, or unexpected payload.
// It is neither a transport failure nor a URA business return code.
type ProtocolError struct {
	InterfaceCode string
	Err           error
}

func (e *ProtocolError) Error() string {
	if e == nil {
		return "efris: protocol error"
	}
	if e.InterfaceCode == "" {
		return fmt.Sprintf("efris: protocol: %v", e.Err)
	}
	return fmt.Sprintf("efris: %s protocol: %v", e.InterfaceCode, e.Err)
}

func (e *ProtocolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// IsReturnCode reports whether err is a URA return code equal to code.
func IsReturnCode(err error, code string) bool {
	var ret *ReturnError
	return errors.As(err, &ret) && ret.Code == code
}
