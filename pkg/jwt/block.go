package jwt

import (
	"sync"
	"time"
)

type TokenBlocklist struct {
	mu     sync.RWMutex
	tokens map[string]time.Time
}

func NewTokenBlocklist() *TokenBlocklist {
	return &TokenBlocklist{
		tokens: make(map[string]time.Time),
	}
}

func (b *TokenBlocklist) Block(token string, exp time.Time) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.tokens[token] = exp
	b.mu.Unlock()
}

func (b *TokenBlocklist) IsBlocked(token string) bool {
	if b == nil {
		return false
	}
	b.mu.RLock()
	exp, ok := b.tokens[token]
	b.mu.RUnlock()
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		b.mu.Lock()
		delete(b.tokens, token)
		b.mu.Unlock()
		return false
	}
	return true
}

func (b *TokenBlocklist) CleanupExpired() {
	if b == nil {
		return
	}
	now := time.Now()
	b.mu.Lock()
	for token, exp := range b.tokens {
		if now.After(exp) {
			delete(b.tokens, token)
		}
	}
	b.mu.Unlock()
}

// 留空默认实例，由上层（global）维护全局唯一实例
