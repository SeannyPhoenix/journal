package doctype

import (
	"github.com/google/uuid"
)

type DocType struct {
	id uuid.UUID
}

var (
	Dimension = newType(uuid.MustParse("5a0564f4-0118-43ad-bf18-7f683a87a9a2"))
	Entry     = newType(uuid.MustParse("297fdf87-07f9-4c7a-adf0-d7d28eff1013"))
)

var validDocTypes = map[string]DocType{}

func newType(id uuid.UUID) DocType {
	return DocType{id: id}
}

func (dt DocType) MarshalText() ([]byte, error) {
	return dt.id.MarshalText()
}

func (dt DocType) MarshalBinary() ([]byte, error) {
	return dt.id.MarshalBinary()
}

func (dt DocType) UnmarshalText(data []byte) error {
	return dt.id.UnmarshalText(data)
}

func (dt DocType) UnmarshalBinary(data []byte) error {
	return dt.id.UnmarshalBinary(data)
}
