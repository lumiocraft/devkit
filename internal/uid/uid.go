// Package uid makes UUIDs: v4 (random) and v7 (time-ordered).
package uid

import (
	"crypto/rand"
	"fmt"
	"sync"
	"time"
)

func format(b [16]byte) string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// V4 returns a random UUID.
func V4() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return format(b)
}

var (
	mu      sync.Mutex
	lastMs  uint64
	counter uint16 // 12 bits, goes in rand_a (RFC 9562 method 1)
)

// V7 returns a time-ordered UUID: 48 bits of Unix milliseconds, a 12 bit
// counter, then random bits. Calls in one process always sort in call order,
// even inside the same millisecond or when the clock steps back.
func V7(t time.Time) string {
	mu.Lock()
	ms := uint64(t.UnixMilli())
	switch {
	case ms > lastMs:
		lastMs = ms
		var seed [2]byte
		_, _ = rand.Read(seed[:])
		counter = uint16(seed[0])&0x07<<8 | uint16(seed[1]) // start low so a burst has room
		counter &= 0x7ff
	default:
		counter++
		if counter > 0x0fff { // counter full: borrow the next millisecond
			lastMs++
			counter = 0
		}
	}
	ms, c := lastMs, counter
	mu.Unlock()

	var b [16]byte
	_, _ = rand.Read(b[:])
	b[0], b[1], b[2] = byte(ms>>40), byte(ms>>32), byte(ms>>24)
	b[3], b[4], b[5] = byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = 0x70 | byte(c>>8)
	b[7] = byte(c)
	b[8] = b[8]&0x3f | 0x80
	return format(b)
}
