package shortener

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const (
	base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base62Len   = len(base62Chars)
)

type Base62Generator struct {
	length int
}

func NewBase62Generator(length int) *Base62Generator {
	if length <= 0 {
		length = 6
	}
	return &Base62Generator{length: length}
}

func (g *Base62Generator) Generate(input string) (string, error) {
	hash := sha256.Sum256([]byte(input))
	
	value := binary.BigEndian.Uint64(hash[:8])
	
	return g.encode(value, g.length), nil
}

func (g *Base62Generator) encode(value uint64, length int) string {
	if length <= 0 {
		return ""
	}
	
	result := make([]byte, length)
	for i := length - 1; i >= 0; i-- {
		result[i] = base62Chars[value%uint64(base62Len)]
		value = value / uint64(base62Len)
		if value == 0 {
			for j := 0; j < i; j++ {
				result[j] = '0'
			}
			break
		}
	}
	
	return string(result)
}

func (g *Base62Generator) WithSalt(input, salt string) (string, error) {
	return g.Generate(fmt.Sprintf("%s:%s", input, salt))
}
