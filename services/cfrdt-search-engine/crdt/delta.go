package crdt

import (
	"encoding/json"
	"fmt"
	"reflect"
	"search-engine/models"
	"time"
)

type FieldOperation struct {
	Field    string      `json:"field"` // Field name (e.g., "Name", "Content", "Tags")
	OldValue interface{} `json:"old_value,omitempty"`
	NewValue interface{} `json:"new_value"`
	OpType   string      `json:"op_type"` // "set", "append", "remove", "clear"
}

// DocumentDelta represents changes to a document
type DocumentDelta struct {
	DocumentID string           `json:"document_id"`
	Operations []FieldOperation `json:"operations"`
	Timestamp  time.Time        `json:"timestamp"`
	Version    int64            `json:"version"`
}

// DeltaCRDTOperation represents a CRDT operation with delta
type DeltaCRDTOperation struct {
	ID        string           `json:"id"`
	Type      OperationType    `json:"type"`
	Delta     *DocumentDelta   `json:"delta,omitempty"`
	Document  *models.Document `json:"document,omitempty"`
	Timestamp time.Time        `json:"timestamp"`
	NodeID    string           `json:"node_id"`
	Version   int64            `json:"version"`
}

type DeltaGenerator struct{}

func NewDeltaGenerator() *DeltaGenerator {
	return &DeltaGenerator{}
}
func (d *DeltaGenerator) GenerateDelta(documentID string, oldDoc, newDoc *models.Document) *DocumentDelta {
	operations := []FieldOperation{}
	timestamp := time.Now()

	if oldDoc == nil {
		// New document - all fields are new
		operations = append(operations, FieldOperation{
			Field:    "Type",
			NewValue: newDoc.Type,
			OpType:   "set",
		})
		operations = append(operations, FieldOperation{
			Field:    "Name",
			NewValue: newDoc.Name,
			OpType:   "set",
		})
		operations = append(operations, FieldOperation{
			Field:    "Url",
			NewValue: newDoc.Url,
			OpType:   "set",
		})
		operations = append(operations, FieldOperation{
			Field:    "Content",
			NewValue: newDoc.Content,
			OpType:   "set",
		})
		operations = append(operations, FieldOperation{
			Field:    "Tags",
			NewValue: newDoc.Tags,
			OpType:   "set",
		})
	} else {
		// Compare fields and generate operations for changes
		if oldDoc.Type != newDoc.Type {
			operations = append(operations, FieldOperation{
				Field:    "Type",
				OldValue: oldDoc.Type,
				NewValue: newDoc.Type,
				OpType:   "set",
			})
		}

		if oldDoc.Name != newDoc.Name {
			operations = append(operations, FieldOperation{
				Field:    "Name",
				OldValue: oldDoc.Name,
				NewValue: newDoc.Name,
				OpType:   "set",
			})
		}

		if oldDoc.Url != newDoc.Url {
			operations = append(operations, FieldOperation{
				Field:    "Url",
				OldValue: oldDoc.Url,
				NewValue: newDoc.Url,
				OpType:   "set",
			})
		}

		if oldDoc.Content != newDoc.Content {
			operations = append(operations, FieldOperation{
				Field:    "Content",
				OldValue: oldDoc.Content,
				NewValue: newDoc.Content,
				OpType:   "set",
			})
		}

		if !reflect.DeepEqual(oldDoc.Tags, newDoc.Tags) {
			operations = append(operations, FieldOperation{
				Field:    "Tags",
				OldValue: oldDoc.Tags,
				NewValue: newDoc.Tags,
				OpType:   "set",
			})
		}
	}

	return &DocumentDelta{
		DocumentID: documentID,
		Operations: operations,
		Timestamp:  timestamp,
		Version:    timestamp.UnixNano(),
	}
}

func (d *DeltaGenerator) ApplyDelta(currentDoc *models.Document, delta *DocumentDelta) (*models.Document, error) {
	var result *models.Document
	if currentDoc == nil {
		result = &models.Document{}
	} else {
		docBytes, err := json.Marshal(currentDoc)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal current document: %w", err)
		}

		result = &models.Document{}
		err = json.Unmarshal(docBytes, result)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal current document: %w", err)
		}
	}

	for _, op := range delta.Operations {
		err := d.applyFieldOperation(result, op)
		if err != nil {
			return nil, fmt.Errorf("failed to apply operation on field %s: %w", op.Field, err)
		}
	}

	return result, nil
}

func (d *DeltaGenerator) applyFieldOperation(doc *models.Document, op FieldOperation) error {
	switch op.Field {
	case "Type":
		if op.OpType == "set" {
			if val, ok := op.NewValue.(string); ok {
				doc.Type = val
			} else {
				return fmt.Errorf("invalid value type for Type field")
			}
		}

	case "Name":
		if op.OpType == "set" {
			if val, ok := op.NewValue.(string); ok {
				doc.Name = val
			} else {
				return fmt.Errorf("invalid value type for Name field")
			}
		}

	case "Url":
		if op.OpType == "set" {
			if val, ok := op.NewValue.(string); ok {
				doc.Url = val
			} else {
				return fmt.Errorf("invalid value type for Url field")
			}
		}

	case "Content":
		if op.OpType == "set" {
			if val, ok := op.NewValue.(string); ok {
				doc.Content = val
			} else {
				return fmt.Errorf("invalid value type for Content field")
			}
		}

	case "Tags":
		switch op.OpType {
		case "set":
			// Replace entire tags array
			if val, ok := op.NewValue.([]interface{}); ok {
				tags := make([]string, len(val))
				for i, v := range val {
					if str, ok := v.(string); ok {
						tags[i] = str
					} else {
						return fmt.Errorf("invalid tag value type")
					}
				}
				doc.Tags = tags
			} else if val, ok := op.NewValue.([]string); ok {
				doc.Tags = val
			} else {
				return fmt.Errorf("invalid value type for Tags field")
			}

		case "append":
			// Add new tag
			if val, ok := op.NewValue.(string); ok {
				doc.Tags = append(doc.Tags, val)
			} else {
				return fmt.Errorf("invalid value type for tag append")
			}

		case "remove":
			// Remove tag
			if val, ok := op.NewValue.(string); ok {
				for i, tag := range doc.Tags {
					if tag == val {
						doc.Tags = append(doc.Tags[:i], doc.Tags[i+1:]...)
						break
					}
				}
			} else {
				return fmt.Errorf("invalid value type for tag remove")
			}

		case "clear":
			doc.Tags = []string{}
		}

	default:
		return fmt.Errorf("unknown field: %s", op.Field)
	}

	return nil
}

func (d *DeltaGenerator) EstimateDeltaSize(delta *DocumentDelta) int {
	data, err := json.Marshal(delta)
	if err != nil {
		return 0
	}
	return len(data)
}

func (d *DeltaGenerator) EstimateDocumentSize(doc *models.Document) int {
	data, err := json.Marshal(doc)
	if err != nil {
		return 0
	}
	return len(data)
}
