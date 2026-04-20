package setting

// SessionIdleTimeoutSeconds controls how long a session can be idle before its
// channel binding and concurrency slot are automatically released.
// Default: 1800 seconds (30 minutes).
var SessionIdleTimeoutSeconds = 1800
