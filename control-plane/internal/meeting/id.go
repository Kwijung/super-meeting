package meeting

import "crypto/rand"

const idAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// GenerateID returns an unguessable, human-readable room id like "abc-defg-hij".
func GenerateID() string {
	const layout = "xxx-xxxx-xxx"
	buf := make([]byte, len(layout))
	rnd := make([]byte, len(layout))
	if _, err := rand.Read(rnd); err != nil {
		panic("meeting: crypto/rand failed: " + err.Error())
	}
	for i, c := range layout {
		if c == '-' {
			buf[i] = '-'
			continue
		}
		buf[i] = idAlphabet[int(rnd[i])%len(idAlphabet)]
	}
	return string(buf)
}
