package numberredis

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/kordar/number"
	"github.com/redis/go-redis/v9"
)

const (
	fieldSerial   = "serial"
	fieldResetKey = "reset_key"
)

// luaNext atomically advances the counter with optional period reset.
// KEYS[1] = hash key
// ARGV[1] = start, ARGV[2] = step, ARGV[3] = resetKey
// Returns new serial.
var luaNext = redis.NewScript(`
local key = KEYS[1]
local start = tonumber(ARGV[1])
local step = tonumber(ARGV[2])
local resetKey = ARGV[3]
local cur = redis.call('HGET', key, 'serial')
local rk = redis.call('HGET', key, 'reset_key')
local serial = 0
if cur then
  serial = tonumber(cur)
end
if not rk then
  rk = ''
end
if resetKey ~= '' and resetKey ~= rk then
  serial = start - step
  rk = resetKey
end
serial = serial + step
redis.call('HSET', key, 'serial', serial, 'reset_key', rk)
return serial
`)

// Engine stores counters in Redis hashes.
type Engine struct {
	rdb    redis.UniversalClient
	prefix string
}

// Option configures the Redis engine.
type Option func(*Engine)

// WithKeyPrefix sets a key prefix (default "number:").
func WithKeyPrefix(prefix string) Option {
	return func(e *Engine) {
		if prefix != "" {
			e.prefix = prefix
		}
	}
}

// New creates a Redis-backed Engine.
func New(rdb redis.UniversalClient, opts ...Option) (*Engine, error) {
	if rdb == nil {
		return nil, errors.New("number-redis: client required")
	}
	e := &Engine{rdb: rdb, prefix: "number:"}
	for _, opt := range opts {
		opt(e)
	}
	return e, nil
}

func (e *Engine) key(bizKey string) string {
	return e.prefix + bizKey
}

func (e *Engine) Next(ctx context.Context, key string, start, step int64, resetKey string) (int64, error) {
	res, err := luaNext.Run(ctx, e.rdb, []string{e.key(key)}, start, step, resetKey).Result()
	if err != nil {
		return 0, err
	}
	switch v := res.(type) {
	case int64:
		return v, nil
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err
	default:
		return 0, fmt.Errorf("number-redis: unexpected next result type %T", res)
	}
}

func (e *Engine) Peek(ctx context.Context, key string, start, step int64, resetKey string) (int64, error) {
	vals, err := e.rdb.HMGet(ctx, e.key(key), fieldSerial, fieldResetKey).Result()
	if err != nil {
		return 0, err
	}
	cur := number.State{}
	if len(vals) >= 1 && vals[0] != nil {
		switch v := vals[0].(type) {
		case string:
			cur.Serial, _ = strconv.ParseInt(v, 10, 64)
		case int64:
			cur.Serial = v
		}
	}
	if len(vals) >= 2 && vals[1] != nil {
		if s, ok := vals[1].(string); ok {
			cur.ResetKey = s
		}
	}
	serial, _ := number.AdvanceSerial(cur, start, step, resetKey)
	return serial, nil
}

func (e *Engine) Reset(ctx context.Context, key string, start, step int64) error {
	st := number.ResetState(start, step)
	return e.rdb.HSet(ctx, e.key(key), fieldSerial, st.Serial, fieldResetKey, st.ResetKey).Err()
}

var _ number.Engine = (*Engine)(nil)
