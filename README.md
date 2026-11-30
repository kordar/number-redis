# number-redis

Redis `Engine` for [`github.com/kordar/number`](https://github.com/kordar/number).

```bash
go get github.com/kordar/number-redis
```

```go
import numberredis "github.com/kordar/number-redis"

eng, _ := numberredis.New(rdb) // redis.UniversalClient; optional WithKeyPrefix
gen, _ := number.NewGenerator(number.Options{Engine: eng})
```

Counters live in hashes `{prefix}{bizKey}` with fields `serial` / `reset_key` (Lua for atomic next).
