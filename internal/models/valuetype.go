package models

import "errors"

var (
	String    = newValueType("S")
	Number    = newValueType("N")
	Binary    = newValueType("B")
	Boolean   = newValueType("BOOL")
	Null      = newValueType("NULL")
	Map       = newValueType("M")
	List      = newValueType("L")
	StringSet = newValueType("SS")
	NumberSet = newValueType("NS")
	BinarySet = newValueType("BS")
)

var ErrInvalidValueType = errors.New("invalid value type")

type ValueType struct {
	value string
	valid bool
}

var validValueTypes = map[string]ValueType{}

func newValueType(value string) ValueType {
	v := ValueType{value: value, valid: true}
	validValueTypes[value] = v
	return v
}

func (vt ValueType) String() string {
	return vt.value
}

func ParseValueType(v string) (ValueType, error) {
	vt, ok := validValueTypes[v]
	if !ok {
		return vt, nil
	}
	return vt, ErrInvalidValueType
}

func MustParseValueType(v string) ValueType {
	vt, err := ParseValueType(v)
	if err != nil {
		panic(err)
	}
	return vt
}
