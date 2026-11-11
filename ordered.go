package phpserialize

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

// OrderedArray is a PHP array that keeps its elements in serialized order.
// Unmarshal decodes arrays into Go maps, which lose that order, and Marshal
// writes maps with sorted keys. Use UnmarshalOrdered and Marshal with an
// OrderedArray when the bytes must survive a round trip unchanged.
type OrderedArray []KeyValue

// KeyValue is one element of an OrderedArray. Key is an int64 or a string, as
// serialized (i: or s:). Value is nil, bool, int64, float64, string or
// OrderedArray.
type KeyValue struct {
	Key   interface{}
	Value interface{}
}

// UnmarshalOrdered decodes a serialized value, keeping every array as an
// OrderedArray. Strings are returned as their raw bytes: unlike Unmarshal it
// does not apply DecodePHPString, because serialize() does not escape strings.
// Objects (O:) are not supported and return an error.
//
// With EscapeSingleQuote set to false, Marshal of the result returns the input
// bytes, except that a float is written in Go's shortest form (d:0.10; comes
// back as d:0.1;).
func UnmarshalOrdered(data []byte) (v interface{}, err error) {
	// The scalar consume functions index past the end of truncated data.
	defer func() {
		if r := recover(); r != nil {
			v, err = nil, fmt.Errorf("corrupt: %v", r)
		}
	}()

	v, _, err = consumeOrdered(data, 0)
	return v, err
}

func consumeOrdered(data []byte, offset int) (interface{}, int, error) {
	if offset >= len(data) {
		return nil, -1, errors.New("corrupt")
	}

	switch data[offset] {
	case 'a':
		return consumeOrderedArray(data, offset)
	case 's':
		return consumeRawString(data, offset)
	case 'b', 'd', 'i', 'N':
		return consumeNext(data, offset)
	}

	return nil, -1, fmt.Errorf("can not consume type %q at offset %d",
		data[offset], offset)
}

func consumeOrderedArray(data []byte, offset int) (OrderedArray, int, error) {
	length, offset, err := consumeIntPart(data, offset+2)
	if err != nil {
		return nil, -1, err
	}
	if length < 0 || !checkType(data, '{', offset) {
		return nil, -1, errors.New("corrupt array")
	}

	// Skip over the '{'
	offset++

	result := make(OrderedArray, 0, length)
	for i := 0; i < length; i++ {
		var kv KeyValue

		switch {
		case checkType(data, 'i', offset):
			kv.Key, offset, err = consumeInt(data, offset)
		case checkType(data, 's', offset):
			kv.Key, offset, err = consumeRawString(data, offset)
		default:
			return nil, -1, errors.New("array key is not an int or string")
		}
		if err != nil {
			return nil, -1, err
		}

		kv.Value, offset, err = consumeOrdered(data, offset)
		if err != nil {
			return nil, -1, err
		}

		result = append(result, kv)
	}

	if !checkType(data, '}', offset) {
		return nil, -1, errors.New("corrupt array")
	}

	// The +1 is for the final '}'
	return result, offset + 1, nil
}

// consumeRawString reads s:N:"...", taking exactly N bytes. Unlike
// consumeString it checks the length against the data and keeps the bytes as
// they are.
func consumeRawString(data []byte, offset int) (string, int, error) {
	length, offset, err := consumeIntPart(data, offset+2)
	if err != nil {
		return "", -1, err
	}

	end := offset + 1 + length
	if length < 0 || !checkType(data, '"', offset) || end+1 >= len(data) ||
		data[end] != '"' || data[end+1] != ';' {
		return "", -1, errors.New("corrupt string")
	}

	// The +2 is to skip over the final '";'
	return string(data[offset+1 : end]), end + 2, nil
}

func marshalOrderedArray(input OrderedArray, options *MarshalOptions) ([]byte, error) {
	var buffer bytes.Buffer
	for _, kv := range input {
		switch k := kv.Key.(type) {
		case int64:
			buffer.Write(MarshalInt(k))
		case int:
			buffer.Write(MarshalInt(int64(k)))
		case string:
			buffer.Write(MarshalString(k, options))
		default:
			return nil, fmt.Errorf("can not encode array key: %T", kv.Key)
		}

		m, err := Marshal(kv.Value, options)
		if err != nil {
			return nil, err
		}

		buffer.Write(m)
	}

	return []byte("a:" + strconv.Itoa(len(input)) + ":{" + buffer.String() + "}"), nil
}
