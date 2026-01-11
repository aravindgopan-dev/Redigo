package protocol

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type ValueType string

const (
	ARRAY   ValueType = "*"
	BULK    ValueType = "$"
	STRING  ValueType = "+"
	INTEGER ValueType = ":"
	ERROR   ValueType = "-"
	NULL    ValueType = ""
)

type Value struct {
	Typ   ValueType
	Bulk  string
	Str   string
	Num   int
	Err   string
	Array []Value
}

func ReadLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	newstring, _ := strings.CutSuffix(line, "\r\n")
	return newstring, nil
}

func ReadBulk(r *bufio.Reader) (Value, error) {
	line, err := ReadLine(r)
	if err != nil {
		return Value{}, err
	}
	len, err := strconv.Atoi(line[1:])
	if err != nil {
		return Value{}, err
	}
	buff := make([]byte, len+2)
	_, err = io.ReadFull(r, buff)

	return Value{
		Typ:  BULK,
		Bulk: string(buff[:len]),
	}, nil
}

func (v *Value) ReadArray(r *bufio.Reader) error {
	line, err := ReadLine(r)
	if err != nil {
		return err
	}

	if len(line) == 0 {
		return errors.New("empty line")
	}

	if line[0] != '*' {
		return errors.New("expected array")
	}
	arrlen, err := strconv.Atoi(line[1:])
	if err != nil {
		return err
	}
	v.Typ = ARRAY

	for range arrlen {
		bulk, err := ReadBulk(r)
		if err != nil {
			return err
		}
		v.Array = append(v.Array, bulk)
	}
	return nil
}

// Marshal converts a Value to RESP protocol format
func (v *Value) Marshal() []byte {
	switch v.Typ {
	case STRING:
		return []byte(fmt.Sprintf("+%s\r\n", v.Str))
	case BULK:
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v.Bulk), v.Bulk))
	case ERROR:
		return []byte(fmt.Sprintf("-%s\r\n", v.Err))
	case NULL:
		return []byte("$-1\r\n")
	case INTEGER:
		return []byte(fmt.Sprintf(":%d\r\n", v.Num))
	case ARRAY:
		result := fmt.Sprintf("*%d\r\n", len(v.Array))
		for _, item := range v.Array {
			result += string(item.Marshal())
		}
		return []byte(result)
	default:
		return []byte("")
	}
}
