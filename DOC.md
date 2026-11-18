# pool
--
    import "github.com/go-i2p/pool"



## Usage

#### type ConnPool

```go
type ConnPool struct {
}
```

ConnPool manages a pool of reusable connections for performance optimization. It
only uses interface types (net.Conn, net.Addr) for maximum compatibility.

#### func  NewConnPool

```go
func NewConnPool(config *PoolConfig) *ConnPool
```
NewConnPool creates a new connection pool with the given configuration

#### func (*ConnPool) Close

```go
func (p *ConnPool) Close() error
```
Close closes idle connections and prevents new connections from being added.
In-use connections are closed when returned via Release() or Discard().

Callers should call Drain() before Close() if they want to wait for
in-flight sessions to complete. If Drain() is called concurrently with
or after Close(), it will still correctly observe in-use connections
and wait for them to be returned.

#### func (*ConnPool) Drain

```go
func (p *ConnPool) Drain(ctx context.Context) error
```
Drain waits for all in-use connections to be returned to the pool.
It blocks until either all connections are idle (in_use == 0) or
the provided context is cancelled. Use this during graceful shutdown
to allow in-flight sessions to complete before calling Close().

Drain does not prevent new connections from being checked out; it
only waits for the current in-use count to reach zero. Callers
should stop accepting new work before calling Drain.

#### func (*ConnPool) Get

```go
func (p *ConnPool) Get(remoteAddr string) net.Conn
```
Get retrieves a connection from the pool for the given remote address. Returns
nil if no suitable connection is available.

#### func (*ConnPool) GetOrDial

```go
func (p *ConnPool) GetOrDial(ctx context.Context, remoteAddr string, dial func(ctx context.Context) (net.Conn, error)) (net.Conn, error)
```
GetOrDial atomically retrieves an idle connection for remoteAddr or, if none
is available, calls dial to create a new one. The dial function is called
outside the pool lock so it may perform blocking I/O (e.g., TCP connect +
Noise handshake), but only one goroutine at a time will dial for a given
remoteAddr. This prevents the TOCTOU race where multiple goroutines
simultaneously discover an empty pool and each dial a fresh connection to
the same NTCP2 router.

The returned connection is wrapped in a PoolConnWrapper. If dial succeeds,
the new connection is added to the pool and checked out in a single
atomic step.

If ctx is cancelled before dial completes, GetOrDial returns ctx.Err().

#### func (*ConnPool) Put

```go
func (p *ConnPool) Put(conn net.Conn) error
```
Put adds a connection to the pool for reuse.

Callers must only Put() connections whose Noise handshake has been
completed. If a ReadyCheck callback is configured in PoolConfig, it is
called before pooling. If ReadyCheck returns false, Put closes the
connection itself and returns a CONNECTION_NOT_READY error — the caller
does NOT need to (and must not) call conn.Close() again. Without a
ReadyCheck, it is the caller's responsibility to ensure the connection is
in a usable state.

Note: the CONNECTION_ALREADY_POOLED (double-put) case is the one exception
where Put does NOT close the connection — the caller still owns it.

#### func (*ConnPool) Release

```go
func (p *ConnPool) Release(remoteAddr string, conn net.Conn) error
```
Release marks a connection as no longer in use, making it available for reuse.
Returns an error if the pool is closed or the connection is not found.

If conn is a *PoolConnWrapper, the wrapper is marked closed so that a
subsequent call to wrapper.Close() returns an ALREADY_CLOSED error instead
of issuing a second release (preventing a double-release vulnerability).

#### func (*ConnPool) Remove

```go
func (p *ConnPool) Remove(remoteAddr string, conn net.Conn) error
```
Remove closes a connection and permanently removes it from the pool.
Use this when a connection is known to be broken.

Returns CONNECTION_NOT_FOUND if the connection was not in the pool
for the given address (the connection is still closed in this case
to avoid resource leaks). Returns nil on success.

#### func (*ConnPool) Snapshot

```go
func (p *ConnPool) Snapshot() []ConnSnapshot
```
Snapshot returns a read-only metadata snapshot of all pooled connections for
diagnostics, monitoring, or testing purposes.

Each returned ConnSnapshot is a value copy containing only metadata fields
(Address, CreatedAt, LastUsedAt, IsInUse). No live net.Conn handle is reachable
from the snapshot, so callers cannot accidentally corrupt pool state or trigger
data races by interacting with the underlying connections.

#### func (*ConnPool) Stats

```go
func (p *ConnPool) Stats() map[string]int
```
Stats returns pool statistics

#### type ConnSnapshot

```go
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
```

ConnSnapshot is a read-only metadata copy of a pooled connection's state at a
point in time. It carries no live resource handles and is safe to store,
compare, and pass freely across goroutines without risk of corrupting pool
state. Use Snapshot() to obtain values of this type.

#### type PoolConfig

```go
type PoolConfig struct {
	// MaxSize is the maximum number of connections per remote address.
	// A value of 0 means no per-address limit is enforced.
	MaxSize int
	// MaxTotal is the maximum total number of connections across all addresses.
	// A zero value means no global limit is enforced.
	MaxTotal int
	// MaxAge is the maximum age of a connection before it is closed.
	MaxAge time.Duration
	// MaxIdle is the maximum idle time before a connection is closed.
	MaxIdle time.Duration
	// HealthCheck is an optional callback to probe connection liveness
	// before returning it from Get(). Return true if healthy.
	HealthCheck func(net.Conn) bool
	// ReadyCheck is an optional callback invoked by Put() to verify that a
	// connection is ready for reuse (e.g., that a Noise handshake has been
	// completed). Return true if the connection is ready to be pooled.
	// When nil, all connections are accepted by Put().
	ReadyCheck func(net.Conn) bool
}
```

PoolConfig configures a connection pool

#### type PoolConnWrapper

```go
type PoolConnWrapper struct {
	net.Conn
}
```

PoolConnWrapper wraps a pooled connection to handle automatic release.
Calling Close() returns the connection to the pool; calling Discard() removes it
permanently.

#### func (*PoolConnWrapper) Close

```go
func (w *PoolConnWrapper) Close() error
```
Close returns the connection to the pool instead of closing it.
Returns an error on double-close or if the pool rejects the connection.

#### func (*PoolConnWrapper) Discard

```go
func (w *PoolConnWrapper) Discard() error
```
Discard closes the underlying connection and permanently removes it from the
pool. Use this when the connection is known to be broken.

#### type PooledConn

```go
type PooledConn struct {
	// Has unexported fields.
}
```

PooledConn represents a connection in the pool with metadata. All fields are
unexported to prevent callers from mutating pool state without holding the pool
mutex. PooledConn is an internal bookkeeping type; use Snapshot() to get a
safe, read-only ConnSnapshot for diagnostics. No accessor on PooledConn hands
out the live net.Conn, so callers cannot reach a mutex-protected connection and
corrupt pool state from outside.
