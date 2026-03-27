local now_ms = tonumber(ARGV[1])
local capacity = tonumber(ARGV[2])
local refill_per_sec = tonumber(ARGV[3])
local cost = tonumber(ARGV[4])
local simulate = tonumber(ARGV[5])
local ttl_ms = tonumber(ARGV[6])

if not now_ms or now_ms < 0 then
  return redis.error_reply("invalid now_ms")
end
if not capacity or capacity <= 0 then
  return redis.error_reply("invalid capacity")
end
if not refill_per_sec or refill_per_sec <= 0 then
  return redis.error_reply("invalid refill_per_sec")
end
if not cost or cost <= 0 then
  return redis.error_reply("invalid cost")
end
if not ttl_ms or ttl_ms <= 0 then
  return redis.error_reply("invalid ttl_ms")
end

local scale = 1000
local capacity_milli = capacity * scale
local cost_milli = cost * scale

local values = redis.call("HMGET", KEYS[1], "tokens_milli", "last_ms")
local tokens_milli = tonumber(values[1])
local last_ms = tonumber(values[2])

if not tokens_milli or not last_ms then
  tokens_milli = capacity_milli
  last_ms = now_ms
end

if now_ms > last_ms then
  local elapsed_ms = now_ms - last_ms
  local refill_milli = elapsed_ms * refill_per_sec
  tokens_milli = math.min(capacity_milli, tokens_milli + refill_milli)
  last_ms = now_ms
end

local allowed = 0
local remaining_milli = tokens_milli
if tokens_milli >= cost_milli then
  allowed = 1
  remaining_milli = tokens_milli - cost_milli
end

local retry_after_ms = 0
if allowed == 0 then
  local deficit_milli = cost_milli - tokens_milli
  retry_after_ms = math.ceil(deficit_milli / refill_per_sec)
end

local reset_at = now_ms
if remaining_milli < capacity_milli then
  local refill_needed = capacity_milli - remaining_milli
  reset_at = now_ms + math.ceil(refill_needed / refill_per_sec)
end

if simulate == 0 then
  local persisted_tokens = tokens_milli
  if allowed == 1 then
    persisted_tokens = remaining_milli
  end
  redis.call("HSET", KEYS[1], "tokens_milli", persisted_tokens, "last_ms", last_ms)
  redis.call("PEXPIRE", KEYS[1], ttl_ms)
end

return {allowed, math.floor(remaining_milli / scale), retry_after_ms, reset_at, tokens_milli}
