package flashsale

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Lua: atomic reserve with idempotency (returns 2=idem hit, 1=ok, 0=reject + reason).
var luaReserve = redis.NewScript(`
local stock_key = KEYS[1]
local user_key = KEYS[2]
local idem_key = KEYS[3]
local qty = tonumber(ARGV[1])
local user_limit = tonumber(ARGV[2])
local reservation_id = ARGV[3]
local idem_ttl = tonumber(ARGV[4])

local existing = redis.call('GET', idem_key)
if existing then
  return {2, existing}
end

local stock = redis.call('GET', stock_key)
if not stock then
  return {0, 'NOT_LOADED'}
end
stock = tonumber(stock)
if stock < qty then
  return {0, 'SOLD_OUT'}
end

local bought = tonumber(redis.call('GET', user_key) or '0')
if bought + qty > user_limit then
  return {0, 'USER_LIMIT'}
end

redis.call('DECRBY', stock_key, qty)
redis.call('INCRBY', user_key, qty)
redis.call('SET', idem_key, reservation_id, 'EX', idem_ttl)
return {1, reservation_id}
`)

var luaRollback = redis.NewScript(`
local stock_key = KEYS[1]
local user_key = KEYS[2]
local idem_key = KEYS[3]
local qty = tonumber(ARGV[1])
redis.call('INCRBY', stock_key, qty)
redis.call('DECRBY', user_key, qty)
if redis.call('GET', idem_key) then
  redis.call('DEL', idem_key)
end
return 1
`)

type StockCache struct {
	rdb *redis.Client
}

func NewStockCache(rdb *redis.Client) *StockCache {
	if rdb == nil {
		return nil
	}
	return &StockCache{rdb: rdb}
}

func stockKey(activityID, productID string) string {
	return fmt.Sprintf("flashsale:act:%s:stock:%s", activityID, productID)
}

func userKey(activityID, userID, productID string) string {
	return fmt.Sprintf("flashsale:act:%s:user:%s:%s", activityID, userID, productID)
}

func idemKey(key string) string {
	return fmt.Sprintf("flashsale:idem:%s", key)
}

func (c *StockCache) PublishActivity(ctx context.Context, a Activity) error {
	if c == nil {
		return fmt.Errorf("redis not configured")
	}
	pipe := c.rdb.Pipeline()
	ttl := time.Until(a.EndAt) + 24*time.Hour
	if ttl < time.Hour {
		ttl = time.Hour
	}
	_ = c.ClearActivityUserCounters(ctx, a.ActivityID)
	for _, sku := range a.SKUs {
		remaining := int(sku.TotalQuota - sku.SoldCount)
		if remaining < 0 {
			remaining = 0
		}
		key := stockKey(a.ActivityID, sku.ProductID)
		pipe.Set(ctx, key, remaining, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

type ReserveResult int

const (
	ReserveOK ReserveResult = iota + 1
	ReserveIdempotent
	ReserveSoldOut
	ReserveUserLimit
	ReserveNotLoaded
)

func (c *StockCache) TryReserve(ctx context.Context, activityID, productID, userID, idempotencyKey, reservationID string, qty int32, userLimit int32, idemTTL time.Duration) (ReserveResult, string, error) {
	if c == nil {
		return 0, "", fmt.Errorf("redis not configured")
	}
	keys := []string{
		stockKey(activityID, productID),
		userKey(activityID, userID, productID),
		idemKey(idempotencyKey),
	}
	res, err := luaReserve.Run(ctx, c.rdb, keys,
		qty, userLimit, reservationID, int(idemTTL.Seconds())).Slice()
	if err != nil {
		return 0, "", err
	}
	code, _ := res[0].(int64)
	switch code {
	case 2:
		rid, _ := res[1].(string)
		return ReserveIdempotent, rid, nil
	case 1:
		rid, _ := res[1].(string)
		return ReserveOK, rid, nil
	default:
		reason, _ := res[1].(string)
		switch reason {
		case "SOLD_OUT":
			return ReserveSoldOut, "", nil
		case "USER_LIMIT":
			return ReserveUserLimit, "", nil
		default:
			return ReserveNotLoaded, reason, nil
		}
	}
}

func (c *StockCache) Rollback(ctx context.Context, activityID, productID, userID, idempotencyKey string, qty int32) error {
	if c == nil {
		return nil
	}
	keys := []string{
		stockKey(activityID, productID),
		userKey(activityID, userID, productID),
		idemKey(idempotencyKey),
	}
	return luaRollback.Run(ctx, c.rdb, keys, qty).Err()
}

func (c *StockCache) ResetUserPurchase(ctx context.Context, activityID, productID, userID string) error {
	if c == nil {
		return nil
	}
	return c.rdb.Del(ctx, userKey(activityID, userID, productID)).Err()
}

func (c *StockCache) ClearActivityUserCounters(ctx context.Context, activityID string) error {
	if c == nil {
		return nil
	}
	pattern := fmt.Sprintf("flashsale:act:%s:user:*", activityID)
	var cursor uint64
	for {
		keys, next, err := c.rdb.Scan(ctx, cursor, pattern, 128).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}

func (c *StockCache) Remaining(ctx context.Context, activityID, productID string) (int32, bool, error) {
	if c == nil {
		return 0, false, nil
	}
	v, err := c.rdb.Get(ctx, stockKey(activityID, productID)).Int()
	if err == redis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return int32(v), true, nil
}
