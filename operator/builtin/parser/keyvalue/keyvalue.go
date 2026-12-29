package keyvalue

import (
	"context"
	"fmt"
	"strings"

	"github.com/observiq/stanza/entry"
	"github.com/observiq/stanza/operator"
	"github.com/observiq/stanza/operator/helper"

	"github.com/hashicorp/go-multierror"
)

func init() {
	operator.Register("key_value_parser", func() operator.Builder { return NewKVParserConfig("") })
}

// NewKVParserConfig creates a new key value parser config with default values
func NewKVParserConfig(operatorID string) *KVParserConfig {
	return &KVParserConfig{
		ParserConfig: helper.NewParserConfig(operatorID, "key_value_parser"),
		Delimiter:    "=",
	}
}

// KVParserConfig is the configuration of a key value parser operator.
type KVParserConfig struct {
	helper.ParserConfig `yaml:",inline"`

	Delimiter string `json:"delimiter" yaml:"delimiter"`
}

// Build will build a key value parser operator.
func (c KVParserConfig) Build(context operator.BuildContext) ([]operator.Operator, error) {
	parserOperator, err := c.ParserConfig.Build(context)
	if err != nil {
		return nil, err
	}

	if len(c.Delimiter) == 0 {
		return nil, fmt.Errorf("delimiter is a required parameter")
	}

	kvParser := &KVParser{
		ParserOperator: parserOperator,
		delimiter:      c.Delimiter,
	}

	return []operator.Operator{kvParser}, nil
}

// KVParser is an operator that parses key value pairs.
type KVParser struct {
	helper.ParserOperator
	delimiter string
}

// Process will parse an entry for key value pairs.
func (kv *KVParser) Process(ctx context.Context, entry *entry.Entry) error {
	return kv.ParserOperator.ProcessWith(ctx, entry, kv.parse)
}

// parse will parse a value as key values.
func (kv *KVParser) parse(value interface{}) (interface{}, error) {
	switch m := value.(type) {
	case string:
		return kv.parser(m, kv.delimiter)
	case []byte:
		return kv.parser(string(m), kv.delimiter)
	default:
		return nil, fmt.Errorf("type %T cannot be parsed as key value pairs", value)
	}
}

func (kv *KVParser) parser(input string, delimiter string) (map[string]interface{}, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("parse from field %s is empty", kv.ParseFrom.String())
	}

	parsed := make(map[string]interface{})

	var err error
	for _, raw := range splitStringByWhitespace(input) {
		key, value, found := strings.Cut(raw, delimiter)
		quoted := len(value) >= 2 && value[0] == '"' && strings.IndexByte(value[1:], '"') == len(value)-2
		if !found || (!quoted && strings.Contains(value, delimiter)) {
			e := fmt.Errorf("expected '%s' to split by '%s' into two items, got %d", raw, delimiter, strings.Count(raw, delimiter)+1)
			err = multierror.Append(err, e)
			continue
		}

		key = cleanString(key)
		value = cleanString(value)

		// TODO: Check if key already exists and fail if so?
		parsed[key] = value
	}

	return parsed, err
}

// split on whitespace and preserve quoted text
func splitStringByWhitespace(input string) []string {
	quoted := false
	raw := strings.FieldsFunc(input, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return !quoted && r == ' '
	})
	return raw
}

// trim leading and trailing space
func cleanString(input string) string {
	if len(input) > 0 && input[0] == '"' {
		input = input[1:]
	}
	if len(input) > 0 && input[len(input)-1] == '"' {
		input = input[:len(input)-1]
	}
	return strings.TrimSpace(input)
}
