package ssh

import (
	"io"
	"net"
	"os"
	"sync"
	"time"
)

// chunksHeld is how many writes one end holds before a write waits for the other end to read: enough for both ends to
// write their version line and first packets at once, as SSH does.
const chunksHeld = 64

// The network name of a connection in memory, and the address of its server's end, which is also the address of a
// client that names none.
const (
	memoryNetwork = "memory"
	memoryAddress = "memory"
)

// memoryConnections returns both ends of a connection in memory from a client's address, so a synctest bubble sees
// the server's goroutines blocked on a channel, which it does not for a socket.
func memoryConnections(clientAddress string) (*memoryConnection, *memoryConnection) {
	toServer, toClient := make(chan []byte, chunksHeld), make(chan []byte, chunksHeld)
	clientEnd, serverEnd := newConnectionEnd(), newConnectionEnd()
	clientEndpoint, serverEndpoint := memoryEndpoint{address: clientAddress}, memoryEndpoint{address: memoryAddress}
	client := &memoryConnection{
		incoming: toClient, outgoing: toServer, own: clientEnd, peer: serverEnd, unread: nil,
		reading: newConnectionDeadline(), writing: newConnectionDeadline(), local: clientEndpoint, remote: serverEndpoint,
	}
	server := &memoryConnection{
		incoming: toServer, outgoing: toClient, own: serverEnd, peer: clientEnd, unread: nil,
		reading: newConnectionDeadline(), writing: newConnectionDeadline(), local: serverEndpoint, remote: clientEndpoint,
	}
	return client, server
}

// connectionEnd is one end of a connection in memory; it closes once.
type connectionEnd struct {
	closed  chan struct{}
	closing *sync.Once
}

func newConnectionEnd() connectionEnd {
	return connectionEnd{closed: make(chan struct{}), closing: new(sync.Once)}
}

// close closes the end on its first call.
func (end connectionEnd) close() {
	end.closing.Do(func() { close(end.closed) })
}

// memoryConnection is one end of a connection in memory; each write is a chunk for the other end.
type memoryConnection struct {
	incoming <-chan []byte
	outgoing chan<- []byte
	own      connectionEnd
	peer     connectionEnd
	// unread is what is left of the last chunk read.
	unread  []byte
	reading *connectionDeadline
	writing *connectionDeadline
	local   memoryEndpoint
	remote  memoryEndpoint
}

func (connection *memoryConnection) Read(buffer []byte) (int, error) {
	if len(connection.unread) == 0 {
		chunk, err := connection.nextChunk()
		if err != nil {
			return 0, err
		}
		connection.unread = chunk
	}
	count := copy(buffer, connection.unread)
	connection.unread = connection.unread[count:]
	return count, nil
}

// nextChunk returns the next chunk the other end wrote, or the end of its writes once it has closed.
func (connection *memoryConnection) nextChunk() ([]byte, error) {
	select {
	case chunk := <-connection.incoming:
		return chunk, nil
	case <-connection.own.closed:
		return nil, net.ErrClosed
	case <-connection.peer.closed:
		return connection.lastChunk()
	case <-connection.reading.reached():
		return nil, os.ErrDeadlineExceeded
	}
}

// lastChunk returns a chunk the other end wrote before it closed, or the end of its writes.
func (connection *memoryConnection) lastChunk() ([]byte, error) {
	select {
	case chunk := <-connection.incoming:
		return chunk, nil
	default:
		return nil, io.EOF
	}
}

func (connection *memoryConnection) Write(data []byte) (int, error) {
	select {
	case connection.outgoing <- append([]byte(nil), data...):
		return len(data), nil
	case <-connection.own.closed:
		return 0, net.ErrClosed
	case <-connection.peer.closed:
		return 0, net.ErrClosed
	case <-connection.writing.reached():
		return 0, os.ErrDeadlineExceeded
	}
}

func (connection *memoryConnection) Close() error {
	connection.own.close()
	return nil
}

func (connection *memoryConnection) LocalAddr() net.Addr {
	return connection.local
}

func (connection *memoryConnection) RemoteAddr() net.Addr {
	return connection.remote
}

func (connection *memoryConnection) SetDeadline(moment time.Time) error {
	connection.reading.set(moment)
	connection.writing.set(moment)
	return nil
}

func (connection *memoryConnection) SetReadDeadline(moment time.Time) error {
	connection.reading.set(moment)
	return nil
}

func (connection *memoryConnection) SetWriteDeadline(moment time.Time) error {
	connection.writing.set(moment)
	return nil
}

// connectionDeadline is when a connection in memory gives up reading or writing, on the bubble's clock. It is built as
// net.Pipe's is, so a waiting read or write sees the deadline move.
type connectionDeadline struct {
	mutex sync.Mutex
	timer *time.Timer
	// passed closes when the deadline passes and is kept until then.
	passed chan struct{}
}

func newConnectionDeadline() *connectionDeadline {
	return &connectionDeadline{mutex: sync.Mutex{}, timer: nil, passed: make(chan struct{})}
}

// set moves the deadline to a time, or removes it with the zero time.
func (deadline *connectionDeadline) set(moment time.Time) {
	deadline.mutex.Lock()
	defer deadline.mutex.Unlock()
	if deadline.timer != nil && !deadline.timer.Stop() {
		// The timer has fired: wait for it to close the channel.
		<-deadline.passed
	}
	deadline.timer = nil
	if isClosed(deadline.passed) {
		deadline.passed = make(chan struct{})
	}
	if moment.IsZero() {
		return
	}
	if wait := time.Until(moment); wait > 0 {
		deadline.timer = time.AfterFunc(wait, func() { close(deadline.passed) })
		return
	}
	close(deadline.passed)
}

// reached returns a channel that closes when the current deadline passes.
func (deadline *connectionDeadline) reached() <-chan struct{} {
	deadline.mutex.Lock()
	defer deadline.mutex.Unlock()
	return deadline.passed
}

// isClosed reports whether the channel is closed.
func isClosed(channel <-chan struct{}) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}

// memoryEndpoint is the address of one end of a connection in memory.
type memoryEndpoint struct {
	address string
}

func (memoryEndpoint) Network() string { return memoryNetwork }

func (endpoint memoryEndpoint) String() string { return endpoint.address }
