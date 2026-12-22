package shortener

import "crypto/rand"

const (
	codeLen  = 7
	alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	byteValues         = 256
	unbiasedByteCutoff = byteValues - byteValues%len(alphabet)
)

func newCode() string {
	out := make([]byte, 0, codeLen)
	buf := make([]byte, codeLen*2)
	for len(out) < codeLen {
		rand.Read(buf)
		for _, b := range buf {
			if int(b) >= unbiasedByteCutoff {
				continue
			}
			out = append(out, alphabet[int(b)%len(alphabet)])
			if len(out) == codeLen {
				break
			}
		}
	}
	return string(out)
}
