package main

import "crypto/rand"

const (
	codeLen  = 7
	alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

// newCode returns a random base62 code.
func newCode() string {
	out := make([]byte, 0, codeLen)
	buf := make([]byte, codeLen*2)
	for len(out) < codeLen {
		rand.Read(buf)
		for _, b := range buf {
			// 248 = 62*4. Dropping bytes >= 248 keeps b%62 uniform (no modulo bias).
			if b >= 248 {
				continue
			}
			out = append(out, alphabet[b%62])
			if len(out) == codeLen {
				break
			}
		}
	}
	return string(out)
}
