package efris

import (
	"encoding/json"
	"errors"
)

func decodeJSON(code string, raw json.RawMessage, dest any) error {
	if len(raw) == 0 {
		return &ProtocolError{InterfaceCode: code, Err: errors.New("response content is empty")}
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		return &ProtocolError{InterfaceCode: code, Err: errors.New("response is not valid JSON")}
	}
	return nil
}
