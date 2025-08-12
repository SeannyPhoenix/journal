package models

import (
	"errors"
	"fmt"
)

var ErrInvalidStringValue = errors.New("invalid name")

type stringValue struct {
	value string
}

func (n stringValue) String() string {
	return n.value
}

func (n stringValue) MarshalText() ([]byte, error) {
	if n.value == "" {
		return nil, ErrInvalidStringValue
	}
	return []byte(n.value), nil
}

func (n *stringValue) UnmarshalText(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("cannot unmarshal empty string into name: %w", ErrInvalidStringValue)
	}
	n.value = string(data)
	return nil
}

func ParseName(v string) (stringValue, error) {
	if v == "" {
		return stringValue{}, ErrInvalidStringValue
	}
	return stringValue{value: v}, nil
}

func MustParseName(v string) stringValue {
	n, err := ParseName(v)
	if err != nil {
		panic(err)
	}
	return n
}
