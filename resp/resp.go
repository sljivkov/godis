// Package resp for creating response
package resp

import "fmt"

func Error(err string) []byte {
	return []byte("-ERR " + err + "\r\n")
}

func Null() []byte {
	return []byte("$-1\r\n")
}

func Bulk(value string) []byte {
	return fmt.Appendf(nil, "$%d\r\n%s\r\n", len(value), value)
}

func OK() []byte {
	return []byte("+OK\r\n")
}
