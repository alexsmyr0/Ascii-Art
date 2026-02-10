package model

import "errors"

// Entry represents a single key-value property.
type Entry struct {
	Key   string
	Value interface{}
}

// PropertyType indicates the type of property.
type PropertyType string

const (
	Text                         = "--text"
	Font                         = "--font"
	Reverse                      = "--reverse"
	Align                        = "--align"
	Color                        = "--color"
	Output                       = "--output"
	StringType      PropertyType = "string"
	StringTupleType PropertyType = "string_tuple"
)

// PropertyDefinition describes a property’s type and default value.
type PropertyDefinition struct {
	Type         PropertyType
	DefaultValue interface{}
}

// PropertyRegistry holds the valid properties.
var PropertyRegistry = map[string]PropertyDefinition{
	Text:    {Type: StringType, DefaultValue: ""},
	Font:    {Type: StringType, DefaultValue: "standard"},
	Reverse: {Type: StringType, DefaultValue: nil},
	Align:   {Type: StringType, DefaultValue: "LEFT"},
	Color:   {Type: StringTupleType, DefaultValue: nil},
}

// ValidateEntry checks whether the entry has a valid key and value type.
func ValidateEntry(entry Entry) error {
	definition, exists := PropertyRegistry[entry.Key]
	if !exists {
		return errors.New("invalid property key: " + entry.Key)
	}
	switch definition.Type {
	case StringType:
		if _, ok := entry.Value.(string); !ok {
			return errors.New("property value must be a string")
		}
	case StringTupleType:
		if _, ok := entry.Value.([2]string); !ok {
			return errors.New("property value must be a [2]string")
		}
	default:
		return errors.New("unsupported property type")
	}
	return nil
}
