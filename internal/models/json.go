package models

import (
	"database/sql/driver"
	"encoding/json"
)

type JsonSlice []string

func (pc *JsonSlice) Scan(val interface{}) error {
	switch v := val.(type) {
	case []byte:
		json.Unmarshal(v, &pc)
		return nil
	case string:
		json.Unmarshal([]byte(v), &pc)
		return nil
	default:
		return nil
	}
}

func (pc JsonSlice) Value() (driver.Value, error) {
	return json.Marshal(pc)
}
