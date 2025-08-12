package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/seannyphoenix/journal/internal/models/doctype"
)

type Document struct {
}

type Dimension struct {
	ID        uuid.UUID       `json:"id"`
	Type      doctype.DocType `'json:"type"`
	Name      string          `json:"name"`
	Indexed   bool            `json:"indexed"`
	ValueType string          `json:"valueType"`
	ValueUnit string          `json:"valueUnit"`
}

type Entry struct {
	ID   uuid.UUID       `json:"id"`
	Type doctype.DocType `'json:"type"`

	Timestamp time.Time         `json:"timestamp"`
	Account   uuid.UUID         `json:"account"`
	Features  map[uuid.UUID]any `json:"features"`
}

var (
	initTime = time.Now()

	Metric = []any{
		Dimension{
			ID:        uuid.MustParse("023989f8-1edb-4b64-96ca-d6507d4cf82f"),
			Type:      doctype.Dimension,
			Name:      "Length (m)",
			ValueType: "float",
			ValueUnit: "meter",
		},
		Dimension{
			ID:        uuid.MustParse("2ecdcc72-fd78-4898-bc2d-97ad4a0e1e33"),
			Type:      doctype.Dimension,
			Name:      "Length (ft)",
			ValueType: "float",
			ValueUnit: "foot",
		},
	}
)
