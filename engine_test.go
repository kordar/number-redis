package numberredis_test

import (
	"context"
	"testing"

	numberredis "github.com/kordar/number-redis"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestRedisEngine_NextPeekReset(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	eng, err := numberredis.New(rdb, numberredis.WithKeyPrefix("n:"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	s1, err := eng.Next(ctx, "K1", 1, 1, "20261020")
	if err != nil || s1 != 1 {
		t.Fatalf("s1=%d err=%v", s1, err)
	}
	s2, err := eng.Next(ctx, "K1", 1, 1, "20261020")
	if err != nil || s2 != 2 {
		t.Fatalf("s2=%d err=%v", s2, err)
	}
	peek, err := eng.Peek(ctx, "K1", 1, 1, "20261020")
	if err != nil || peek != 3 {
		t.Fatalf("peek=%d err=%v", peek, err)
	}
	s3, err := eng.Next(ctx, "K1", 1, 1, "20261021")
	if err != nil || s3 != 1 {
		t.Fatalf("day reset s3=%d err=%v", s3, err)
	}
	if err := eng.Reset(ctx, "K1", 1, 1); err != nil {
		t.Fatal(err)
	}
	s4, err := eng.Next(ctx, "K1", 1, 1, "")
	if err != nil || s4 != 1 {
		t.Fatalf("after reset s4=%d err=%v", s4, err)
	}
}
