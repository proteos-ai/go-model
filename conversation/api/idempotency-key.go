package conversationapi

// IdempotencyKeyHeader is the request header that makes a send
// (POST /messages/send) or a channel action (POST /channel-actions) safe to
// repeat: the first request with a key creates the message or the act, and
// every later request of the organisation with the same key gets that same
// row back, as it stands by then, without anything reaching the provider
// again. The value is trimmed; an empty one is no key.
const IdempotencyKeyHeader = "Idempotency-Key"

// IdempotencyKeyMaxLength is the longest key the service accepts, in
// characters; a longer one is refused with 400 idempotency_key_too_long.
const IdempotencyKeyMaxLength = 255
