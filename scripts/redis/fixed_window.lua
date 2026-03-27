local now_ms = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local cost = tonumber(ARGV[4])
local simulate = tonumber(ARGV[5])

if not now_ms or now_ms < 0 then
  return redis.error_reply("invalid now_ms")
end
if not window_ms or window_ms <= 0 then
  return redis.error_reply("invalid window_ms")
end
if not limit or limit <= 0 then
  return redis.error_reply("invalid limit")
end
if not cost or cost <= 0 then
  return redis.error_reply("invalid cost")
end

local reset_at = (math.floor(now_ms / window_ms) + 1) * window_ms
local retry_after_ms = math.max(reset_at - now_ms, 0)
local current = tonumber(redis.call("GET", KEYS[1]) or "0")
local next_value = current + cost
local allowed = 0
local remaining = 0

if next_value <= limit then
  allowed = 1
  remaining = limit - next_value
  if simulate == 0 then
    local new_value = redis.call("INCRBY", KEYS[1], cost)
    if tonumber(new_value) == cost then
      redis.call("PEXPIRE", KEYS[1], retry_after_ms + window_ms)
    end
    remaining = limit - tonumber(new_value)
  end
else
  remaining = 0
end

return {allowed, remaining, retry_after_ms, reset_at, current}
