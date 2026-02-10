package input

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"ascii-art/internal/data/model"
	"ascii-art/internal/util"
)

const UsageError = "Usage: ./app [OPTION] [INPUT] [BANNER]"

// Parser parses command-line arguments into structured entries.
type Parser struct {
	args []string
}

func NewParser(args []string) *Parser {
	return &Parser{args: args}
}

// dequeue removes and returns the next argument from the queue.
func (p *Parser) dequeue() (string, error) {
	if len(p.args) == 0 {
		return "", errors.New("no arguments left")
	}
	arg := p.args[0]
	p.args = p.args[1:]
	return arg, nil
}

// peek returns the next argument without removing it from the queue.
func (p *Parser) peek() (string, error) {
	if len(p.args) == 0 {
		return "", errors.New("no arguments left")
	}
	return p.args[0], nil
}

// ParseInput converts command-line arguments into a map of property entries.
func (p *Parser) ParseInput() (map[string]model.Entry, error) {
	entries := make(map[string]model.Entry)
	for len(p.args) > 0 {
		arg, err := p.dequeue()
		if err != nil {
			return nil, fmt.Errorf("%s\n%s", err.Error(), UsageError)
		}

		if strings.HasPrefix(arg, "--") {
			key, entry, err := p.processProperty(arg)
			if err != nil {
				return nil, err
			}
			entries[key] = entry
		} else {
			if err := p.handlePropertyLessArg(arg, entries); err != nil {
				return nil, err
			}
		}
	}
	return entries, nil
}

// processProperty parses properties given in the form "--key=value" or "--key=value target".
func (p *Parser) processProperty(rawProperty string) (string, model.Entry, error) {
	split := strings.SplitN(rawProperty, "=", 2)
	if len(split) != 2 || len(split[1]) == 0 {
		return "", model.Entry{}, fmt.Errorf("property '%s' lacks a value; expected format --key=value", rawProperty)
	}
	key, value := split[0], split[1]
	entry := model.Entry{Key: key}

	definition, exists := model.PropertyRegistry[key]
	if !exists {
		// Use Hamming distance to suggest a similar key.
		suggestion := p.suggestKey(key)
		if suggestion != "" {
			return "", model.Entry{}, fmt.Errorf("invalid property key '%s'. Did you mean '%s'?", key, suggestion)
		}
		return "", model.Entry{}, fmt.Errorf("invalid property key '%s'. No similar key found", key)
	}

	switch definition.Type {
	case model.StringType:
		entry.Value = value

	case model.StringTupleType:
		// Special handling for --color: second value is optional.
		if key == "--color" {
			if len(p.args) > 0 {
				nextArg, err := p.peek()
				if err == nil && !strings.HasPrefix(nextArg, "--") {
					secondValue, _ := p.dequeue()
					entry.Value = [2]string{value, secondValue}
				} else {
					// No valid second argument; treat as coloring the entire text.
					entry.Value = [2]string{value, ""}
				}
			} else {
				// No more tokens; treat as coloring the entire text.
				entry.Value = [2]string{value, ""}
			}
		}

	default:
		return "", model.Entry{}, fmt.Errorf("unsupported property type for key '%s'", key)
	}

	if err := model.ValidateEntry(entry); err != nil {
		return "", model.Entry{}, fmt.Errorf("validation failed for property '%s': %w", key, err)
	}
	return key, entry, nil
}

// handlePropertyLessArg assigns positional (property-less) arguments to default keys (e.g. text then font).
func (p *Parser) handlePropertyLessArg(arg string, entries map[string]model.Entry) error {
	// Allow positional arguments if they match the default properties ("text" or "font").
	lowerArg := strings.ToLower(arg)
	if lowerArg != strings.ToLower(model.Text) && lowerArg != strings.ToLower(model.Font) {
		// For any other argument, check if it accidentally matches a property key.
		for key := range model.PropertyRegistry {
			trimmed := strings.TrimPrefix(key, "--")
			if strings.EqualFold(arg, trimmed) {
				return fmt.Errorf("unexpected argument '%s': it looks like a property key. Please use the '--%s=value' syntax", arg, trimmed)
			}
		}
	}

	// Assign the argument to a default property in order: first to text, then to font.
	if _, exists := entries[model.Text]; !exists {
		entries[model.Text] = model.Entry{Key: model.Text, Value: arg}
		return nil
	}
	if _, exists := entries[model.Font]; !exists {
		entries[model.Font] = model.Entry{Key: model.Font, Value: arg}
		return nil
	}
	return fmt.Errorf("unexpected argument: '%s'", arg)
}

// suggestKey suggests the closest valid property key based on Hamming distance.
func (p *Parser) suggestKey(invalidKey string) string {
	return util.MinHammingDistanceMapKeys(invalidKey)
}

// PrintUsage outputs usage instructions.
func (p *Parser) PrintUsage() {
	log.Println(UsageError)
	log.Println("Options:")
	for key, definition := range model.PropertyRegistry {
		log.Printf("  %s: (default: %v)\n", key, definition.DefaultValue)
	}
}
