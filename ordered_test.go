package phpserialize_test

import (
	"reflect"
	"testing"

	"github.com/cameront/phpserialize"
)

func TestUnmarshalOrderedRoundTrip(t *testing.T) {
	tests := map[string]string{
		"int":                   "i:-8;",
		"float":                 "d:1.5;",
		"bool":                  "b:1;",
		"nil":                   "N;",
		"string":                `s:5:"hello";`,
		"empty array":           "a:0:{}",
		"int keys out of order": `a:3:{i:2;s:1:"c";i:0;s:1:"a";i:10;s:1:"b";}`,
		"string keys in order":  `a:2:{s:1:"z";i:1;s:1:"a";i:2;}`,
		"mixed keys":            `a:3:{i:0;s:1:"x";s:3:"url";s:5:"x.jpg";i:1;N;}`,
		"nested":                `a:1:{i:0;a:2:{s:3:"url";s:5:"x.jpg";s:4:"sort";i:3;}}`,
		"utf8 byte length":      `s:6:"Björk";`,
		"quote and backslash":   `s:12:"it's a \n \x";`,
		"string holding quote":  `s:3:"a";";`,
	}

	options := phpserialize.DefaultMarshalOptions()
	options.EscapeSingleQuote = false

	for testName, input := range tests {
		t.Run(testName, func(t *testing.T) {
			v, err := phpserialize.UnmarshalOrdered([]byte(input))
			expectErrorToNotHaveOccurred(t, err)

			out, err := phpserialize.Marshal(v, options)
			expectErrorToNotHaveOccurred(t, err)

			if string(out) != input {
				t.Errorf("Expected:\n  %s\nGot:\n  %s", input, out)
			}
		})
	}
}

func TestUnmarshalOrderedTypes(t *testing.T) {
	v, err := phpserialize.UnmarshalOrdered(
		[]byte(`a:3:{i:1;s:1:"a";s:1:"k";a:1:{i:0;d:2.5;}s:1:"n";b:0;}`))
	expectErrorToNotHaveOccurred(t, err)

	expected := phpserialize.OrderedArray{
		{Key: int64(1), Value: "a"},
		{Key: "k", Value: phpserialize.OrderedArray{{Key: int64(0), Value: 2.5}}},
		{Key: "n", Value: false},
	}
	if !reflect.DeepEqual(v, expected) {
		t.Errorf("Expected:\n  %#v\nGot:\n  %#v", expected, v)
	}
}

func TestUnmarshalOrderedErrors(t *testing.T) {
	tests := map[string]string{
		"empty":               "",
		"object":              `O:8:"stdClass":0:{}`,
		"string too long":     `s:10:"abc";`,
		"string too short":    `s:1:"abc";`,
		"truncated array":     `a:2:{i:0;i:1;`,
		"missing close brace": `a:1:{i:0;i:1;i:1;i:2;}`,
		"float key":           `a:1:{d:1.5;i:1;}`,
		"truncated bool":      "b",
		"unknown type":        "x:1;",
	}

	for testName, input := range tests {
		t.Run(testName, func(t *testing.T) {
			if _, err := phpserialize.UnmarshalOrdered([]byte(input)); err == nil {
				t.Errorf("Expected an error for %q", input)
			}
		})
	}
}

func TestMarshalOrderedArrayKeyTypes(t *testing.T) {
	out, err := phpserialize.Marshal(phpserialize.OrderedArray{
		{Key: 3, Value: "a"},
		{Key: "3", Value: "b"},
	}, nil)
	expectErrorToNotHaveOccurred(t, err)

	expected := `a:2:{i:3;s:1:"a";s:1:"3";s:1:"b";}`
	if string(out) != expected {
		t.Errorf("Expected:\n  %s\nGot:\n  %s", expected, out)
	}

	_, err = phpserialize.Marshal(phpserialize.OrderedArray{{Key: 1.5, Value: "a"}}, nil)
	if err == nil {
		t.Error("Expected an error for a float key")
	}
}
