package pool

import (
	"net"
	"time"
)

// ConnSnapshot is a read-only metadata copy of a pooled connection's state
// at a point in time. It carries no live resource handles and is safe to
// store, compare, and pass freely across goroutines without risk of corrupting
// pool state. Use Snapshot() to obtain values of this type.
type ConnSnapshot struct {
	// Address is the remote address string used as the pool key.
	Address string
	// CreatedAt is the time the connection was added to the pool.
	CreatedAt time.Time
	// LastUsedAt is the time the connection was last returned from Get().
	LastUsedAt time.Time
	// IsInUse reports whether the connection is currently checked out.
	IsInUse bool
}

// PooledConn represents a connection in the pool with metadata.
// All fields are unexported to prevent callers from mutating pool state
// without holding the pool mutex. PooledConn is an internal bookkeeping
// type; use Snapshot() to get a safe, read-only ConnSnapshot for diagnostics.
//
// No accessor on PooledConn hands out the live net.Conn. The only exported way
// to inspect a pooled connection is ConnPool.Snapshot(), which returns
// ConnSnapshot value copies carrying no live handle. This closes the
// exported-NetConn ownership bypass (POOL-010 / GAP-2): callers can no longer
// reach a mutex-protected net.Conn and corrupt pool state from outside.
type PooledConn struct {
	conn       net.Conn
	created    time.Time
	lastUsed   time.Time
	inUse      bool
	remoteAddr string
}
