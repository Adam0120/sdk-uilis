package models

import (
	"bytes"
	"database/sql/driver"
	"errors"
	json "github.com/json-iterator/go"
)

type Json []byte

func (j Json) Value() (driver.Value, error) {
	if j.IsNull() {
		return nil, nil
	}
	return string(j), nil
}

func (j *Json) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	s, ok := value.([]byte)
	if !ok {
		_ = errors.New("invalid Scan Source")
	}
	*j = append((*j)[0:0], s...)
	return nil
}

func (j Json) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return j, nil
}

func (j *Json) UnmarshalJSON(data []byte) error {
	if j == nil {
		return errors.New("null point exception")
	}
	*j = append((*j)[0:0], data...)
	return nil
}

func (j Json) IsNull() bool {
	return len(j) == 0 || string(j) == "null"
}

func (j Json) Equals(j1 Json) bool {
	return bytes.Equal(j, j1)
}

func (j Json) ToStruct(obj interface{}) error {
	res, err := json.Marshal(j)
	if err != nil {
		return err
	}
	err = json.Unmarshal(res, obj)
	if err != nil {
		return err
	}
	return nil
}
