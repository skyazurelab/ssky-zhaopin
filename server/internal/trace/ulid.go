package trace

import (
	"crypto/rand"
	"strings"
	"sync"
	"time"
)

// Crockford Base32，ULID 规范字母表（去掉 I/L/O/U）。
const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// ULID = 48bit 毫秒时间戳 + 80bit 随机数，编码为 26 字符。
const encodedLen = 26

var (
	ulidMu    sync.Mutex
	lastMS    int64
	lastRand  [10]byte
	randRead  = rand.Read
	timeNowMS = func() int64 { return time.Now().UnixMilli() }
)

// New 生成一个 ULID。同一毫秒内用随机数单调递增，避免排序抖动。
func New() string {
	id := newULIDBytes()
	dst := make([]byte, encodedLen)
	encode(dst, id)
	return string(dst)
}

func newULIDBytes() [16]byte {
	var id [16]byte
	ms := timeNowMS()

	ulidMu.Lock()
	defer ulidMu.Unlock()

	if ms <= lastMS {
		// 同一毫秒（或时钟回拨）时在上一次随机数基础上 +1，保证字典序递增。
		ms = lastMS
		incrementRandom(&lastRand)
	} else {
		lastMS = ms
		if _, err := randRead(lastRand[:]); err != nil {
			// crypto/rand 失败属于不可恢复环境问题，用时间兜底，仍保证 ID 可用。
			fallbackRandom(&lastRand, ms)
		}
	}

	id[0] = byte(ms >> 40)
	id[1] = byte(ms >> 32)
	id[2] = byte(ms >> 24)
	id[3] = byte(ms >> 16)
	id[4] = byte(ms >> 8)
	id[5] = byte(ms)
	copy(id[6:], lastRand[:])
	return id
}

func incrementRandom(randBytes *[10]byte) {
	for i := len(randBytes) - 1; i >= 0; i-- {
		randBytes[i]++
		if randBytes[i] != 0 {
			return
		}
	}
}

func fallbackRandom(randBytes *[10]byte, seed int64) {
	for i := range randBytes {
		randBytes[i] = byte(seed >> (uint(i) * 3))
	}
}

func encode(dst []byte, id [16]byte) {
	dst[0] = alphabet[(id[0]&224)>>5]
	dst[1] = alphabet[id[0]&31]
	dst[2] = alphabet[(id[1]&248)>>3]
	dst[3] = alphabet[((id[1]&7)<<2)|((id[2]&192)>>6)]
	dst[4] = alphabet[(id[2]&62)>>1]
	dst[5] = alphabet[((id[2]&1)<<4)|((id[3]&240)>>4)]
	dst[6] = alphabet[((id[3]&15)<<1)|((id[4]&128)>>7)]
	dst[7] = alphabet[(id[4]&124)>>2]
	dst[8] = alphabet[((id[4]&3)<<3)|((id[5]&224)>>5)]
	dst[9] = alphabet[id[5]&31]
	dst[10] = alphabet[(id[6]&248)>>3]
	dst[11] = alphabet[((id[6]&7)<<2)|((id[7]&192)>>6)]
	dst[12] = alphabet[(id[7]&62)>>1]
	dst[13] = alphabet[((id[7]&1)<<4)|((id[8]&240)>>4)]
	dst[14] = alphabet[((id[8]&15)<<1)|((id[9]&128)>>7)]
	dst[15] = alphabet[(id[9]&124)>>2]
	dst[16] = alphabet[((id[9]&3)<<3)|((id[10]&224)>>5)]
	dst[17] = alphabet[id[10]&31]
	dst[18] = alphabet[(id[11]&248)>>3]
	dst[19] = alphabet[((id[11]&7)<<2)|((id[12]&192)>>6)]
	dst[20] = alphabet[(id[12]&62)>>1]
	dst[21] = alphabet[((id[12]&1)<<4)|((id[13]&240)>>4)]
	dst[22] = alphabet[((id[13]&15)<<1)|((id[14]&128)>>7)]
	dst[23] = alphabet[(id[14]&124)>>2]
	dst[24] = alphabet[((id[14]&3)<<3)|((id[15]&224)>>5)]
	dst[25] = alphabet[id[15]&31]
}

// Valid 判断字符串是否是合法的 26 位 ULID。
func Valid(s string) bool {
	if len(s) != encodedLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if strings.IndexByte(alphabet, c) < 0 {
			return false
		}
	}
	// 首字符只能是 0-7，保证 128bit 不溢出。
	return s[0] >= '0' && s[0] <= '7'
}
