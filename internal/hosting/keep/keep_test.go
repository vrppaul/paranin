package keep

import (
	"errors"
	"io/fs"
	"net"
	"os"
	"syscall"
	"testing"

	"github.com/vrppaul/paranin/internal/fixtures"
)

// Root's user, who may hand a file to any group, and root's group, which a user who is not root is not in
const (
	rootUser  = 0
	rootGroup = 0
)

// readWriteByUserAndGroup is the mode of a socket its user and its group read and write, and no one else.
const readWriteByUserAndGroup fs.FileMode = 0o660

// listening listens on a socket of the settings and closes it when the test ends.
func listening(test *testing.T, settings Settings) net.Listener {
	listener, err := Listen(settings)
	if err != nil {
		test.Fatalf("Listen(%+v) = %v, want no error", settings, err)
	}
	test.Cleanup(func() { _ = listener.Close() })
	return listener
}

// The keep's socket is readable and writable by its user and its group alone, and belongs to the group configured.
func TestTheSocketIsTheKeepsAndItsGroupsAlone(test *testing.T) {
	path := fixtures.SocketIn(test)
	listening(test, Settings{SocketPath: path, GroupID: os.Getgid()})
	status, err := os.Stat(path)
	if err != nil {
		test.Fatalf("Stat(%q) = %v", path, err)
	}
	owner, isUnix := status.Sys().(*syscall.Stat_t)
	if !isUnix || status.Mode().Type() != fs.ModeSocket || status.Mode().Perm() != readWriteByUserAndGroup || int(owner.Gid) != os.Getgid() {
		test.Errorf("the socket is %v of the group %v, want a socket %v of the group %d", status.Mode(), status.Sys(), readWriteByUserAndGroup, os.Getgid())
	}
}

// A keep refuses to start where its socket cannot be made as configured, as for a group its user is not in, and leaves
// no socket behind.
func TestTheKeepRefusesASocketForAGroupNotItsUsers(test *testing.T) {
	if os.Getuid() == rootUser {
		test.Skip("root may hand a socket to any group")
	}
	path := fixtures.SocketIn(test)
	if listener, err := Listen(Settings{SocketPath: path, GroupID: rootGroup}); err == nil {
		_ = listener.Close()
		test.Errorf("Listen for the root group = no error, want a refusal")
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		test.Errorf("after the refusal the path holds %v, want nothing", err)
	}
}

// A socket a keep that stopped left behind is replaced; one another keep answers on, or a file that is no socket, is
// left alone and the keep refuses to start.
func TestWhatStandsAtTheSocketsPathDecidesWhetherTheKeepStarts(test *testing.T) {
	cases := []struct {
		name  string
		leave func(test *testing.T, path string)
		fault error
	}{
		{name: "nothing", leave: leaveNothing, fault: nil},
		{name: "a stopped keep's socket", leave: leaveStoppedSocket, fault: nil},
		{name: "a keep that answers", leave: leaveAnsweringSocket, fault: errServed},
		{name: "a file", leave: leaveFile, fault: errNoSocket},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			path := fixtures.SocketIn(test)
			testCase.leave(test, path)
			listener, err := Listen(Settings{SocketPath: path, GroupID: NoGroup})
			if err == nil {
				_ = listener.Close()
			}
			if !errors.Is(err, testCase.fault) || (testCase.fault == nil) != (err == nil) {
				test.Errorf("Listen over %s = %v, want %v", testCase.name, err, testCase.fault)
			}
		})
	}
}

// leaveNothing leaves the path empty.
func leaveNothing(*testing.T, string) {}

// leaveStoppedSocket leaves a socket no one listens on, as a keep killed leaves it.
func leaveStoppedSocket(test *testing.T, path string) {
	listener, err := net.Listen(unixNetwork, path)
	if err != nil {
		test.Fatalf("listen on %q: %v", path, err)
	}
	listener.(*net.UnixListener).SetUnlinkOnClose(false)
	_ = listener.Close()
}

// leaveAnsweringSocket leaves a socket another keep listens on until the test ends.
func leaveAnsweringSocket(test *testing.T, path string) {
	listener, err := net.Listen(unixNetwork, path)
	if err != nil {
		test.Fatalf("listen on %q: %v", path, err)
	}
	test.Cleanup(func() { _ = listener.Close() })
}

// leaveFile leaves a file that is no socket.
func leaveFile(test *testing.T, path string) {
	if err := os.WriteFile(path, nil, socketMode); err != nil {
		test.Fatalf("write %q: %v", path, err)
	}
}
