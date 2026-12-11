package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

const filterTokenHours = 24

type filterTokens struct {
	key []byte
	now func() time.Time
}

func newFilterTokens() *filterTokens {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	return &filterTokens{key: key, now: time.Now}
}

func (t *filterTokens) forHour(hour int64) string {
	mac := hmac.New(sha256.New, t.key)
	mac.Write([]byte(strconv.FormatInt(hour, 10)))
	return hex.EncodeToString(mac.Sum(nil)[:8])
}

func (t *filterTokens) issue() string {
	return t.forHour(t.now().Unix() / 3600)
}

func (t *filterTokens) valid(token string) bool {
	if token == "" {
		return false
	}
	hour := t.now().Unix() / 3600
	for h := hour; h > hour-filterTokenHours; h-- {
		if hmac.Equal([]byte(token), []byte(t.forHour(h))) {
			return true
		}
	}
	return false
}
