package localfiles

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/url"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/cloudsoda/go-smb2"
)

// The NTSTATUS codes an SMB server answers a sign-in it refuses with, the
// share name it does not know with, and a session it ended with.
const (
	statusLogonFailure          = 0xC000006D
	statusWrongPassword         = 0xC000006A
	statusNoSuchUser            = 0xC0000064
	statusAccountRestriction    = 0xC000006E
	statusPasswordExpired       = 0xC0000071
	statusAccountDisabled       = 0xC0000072
	statusAccountLockedOut      = 0xC0000234
	statusBadNetworkName        = 0xC00000CC
	statusNetworkNameDeleted    = 0xC00000C9
	statusUserSessionDeleted    = 0xC0000203
	statusNetworkSessionExpired = 0xC000035C
)

// readAhead is how much of a file of an SMB share one read asks for: the
// players' small reads would each wait for the server.
const readAhead = 1 << 20

// smbShare reads an SMB share, its session kept open between requests and
// opened again once it fails.
type smbShare struct {
	// addr is the server's host and port, name the share's, and dir the
	// folder in it, with slashes, empty for its root.
	addr, name, dir string
	user, domain    string
	password        string
	// bounds bound what is kept of one folder's listing: its entries and
	// their names.
	bounds listBounds
	// logger logs a panic of the SMB client under do or mounted, which no
	// request's handler or scan stands above to recover.
	logger *slog.Logger

	mu      sync.Mutex
	session *smb2.Session
	share   *smb2.Share
	// alive lasts as long as the session: the files opened in it are read
	// with it, so that ending the session ends their reads too.
	alive context.Context
	end   context.CancelFunc
}

func newSMB(u *url.URL, user, password string, logger *slog.Logger) *smbShare {
	port := u.Port()
	if port == "" {
		port = "445"
	}
	name, dir, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	// DOMAIN\user signs in to a domain.
	domain, account, ok := strings.Cut(user, `\`)
	if !ok {
		domain, account = "", user
	}
	return &smbShare{addr: net.JoinHostPort(u.Hostname(), port), name: name, dir: dir, user: account, domain: domain, password: password,
		bounds: folderBounds, logger: logger}
}

// path is a file's path in the share.
func (c *smbShare) path(rel string) string {
	switch {
	case c.dir == "":
		return rel
	case rel == "":
		return c.dir
	}
	return c.dir + "/" + rel
}

// mounted returns the share and the session's context (see alive),
// signing in to the server when no session is open. A panic of the SMB
// client while signing in fails the sign-in (see panicked).
func (c *smbShare) mounted(ctx context.Context) (mounted *smb2.Share, alive context.Context, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			mounted, alive, err = nil, nil, c.panicked(cause)
		}
	}()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.share != nil {
		return c.share, c.alive, nil
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	dialer := &smb2.Dialer{Initiator: &smb2.NTLMInitiator{User: c.user, Domain: c.domain, Password: c.password}}
	session, err := dialer.Dial(ctx, c.addr)
	if err != nil {
		return nil, nil, smbError(err)
	}
	share, err := session.WithContext(ctx).Mount(c.name)
	if err != nil {
		_ = session.WithContext(ctx).Logoff()
		return nil, nil, smbError(err)
	}
	c.session, c.share = session, share
	c.alive, c.end = context.WithCancel(context.Background())
	return share, c.alive, nil
}

// drop closes the session share was mounted in, unless another one
// replaced it already.
func (c *smbShare) drop(share *smb2.Share) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.share != share || c.session == nil {
		return
	}
	c.logoff()
}

// logoff ends the session, briefly: a server that stopped answering is
// not waited for. The reads under way in it end.
func (c *smbShare) logoff() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = c.session.WithContext(ctx).Logoff()
	c.end()
	c.session, c.share, c.alive, c.end = nil, nil, nil, nil
}

func (c *smbShare) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != nil {
		c.logoff()
	}
}

// do runs op on the share, signing in again once when the session failed:
// the server restarted, or ended it. op gets the share bound to ctx, and
// the session's context. A panic of the SMB client under op fails the
// request (see panicked), and ends the session, whose state is then not
// known.
func (c *smbShare) do(ctx context.Context, op func(share *smb2.Share, alive context.Context) error) (err error) {
	var share *smb2.Share
	defer func() {
		if cause := recover(); cause != nil {
			if share != nil {
				c.drop(share)
			}
			err = c.panicked(cause)
		}
	}()
	for attempt := 0; ; attempt++ {
		var alive context.Context
		share, alive, err = c.mounted(ctx)
		if err != nil {
			return err
		}
		err = op(share.WithContext(ctx), alive)
		if err == nil || !brokenSession(err) || attempt > 0 || ctx.Err() != nil {
			return smbError(err)
		}
		c.drop(share)
	}
}

// panicked logs a panic of the SMB client with its stack, and returns the
// error of the request it ended: the server goes on, and the share is
// asked again when next needed.
func (c *smbShare) panicked(cause any) error {
	c.logger.Error("A network share's request ended on a panic", "address", c.addr, "share", c.name,
		"panic", fmt.Sprint(cause), "stack", string(debug.Stack()))
	return fmt.Errorf("%w: the request ended on a panic: %v", errShareUnreachable, cause)
}

// brokenSession reports whether err tells of a session that no longer
// works, rather than of a file or folder, or of a listing's bound.
func brokenSession(err error) bool {
	var bound *shareBound
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) || errors.Is(err, errIsFile) || errors.As(err, &bound) {
		return false
	}
	var response *smb2.ResponseError
	if errors.As(err, &response) {
		switch response.Code {
		case statusNetworkNameDeleted, statusUserSessionDeleted, statusNetworkSessionExpired:
			return true
		}
		return false
	}
	return true
}

// smbError classes what the server answered (see shareFailure).
func smbError(err error) error {
	var bound *shareBound
	if err == nil || errors.As(err, &bound) {
		return err
	}
	var response *smb2.ResponseError
	if errors.As(err, &response) {
		switch response.Code {
		case statusLogonFailure, statusWrongPassword, statusNoSuchUser, statusAccountRestriction, statusPasswordExpired,
			statusAccountDisabled, statusAccountLockedOut:
			return fmt.Errorf("%w: %v", errShareRefused, err)
		case statusBadNetworkName:
			return fmt.Errorf("%w: %v", fs.ErrNotExist, err)
		}
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) || errors.Is(err, errIsFile) {
		return err
	}
	return fmt.Errorf("%w: %v", errShareUnreachable, err)
}

func (c *smbShare) list(ctx context.Context, rel string) ([]remoteEntry, error) {
	var entries []remoteEntry
	err := c.do(ctx, func(share *smb2.Share, _ context.Context) error {
		var err error
		entries, err = listIn(share, c.path(rel), c.bounds)
		return err
	})
	return entries, err
}

// listIn lists the folder at path in share, within bounds as it reads
// it: errIsFile when it is a file.
func listIn(share *smb2.Share, path string, bounds listBounds) ([]remoteEntry, error) {
	dir, err := share.Open(path)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	if info, err := dir.Stat(); err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, errIsFile
	}
	kept := folderList{bounds: bounds}
	for {
		infos, err := dir.Readdir(256)
		for _, info := range infos {
			if err := kept.another(); err != nil {
				return nil, err
			}
			var entry remoteEntry
			switch name := info.Name(); {
			case name == "." || name == "..":
				continue
			case info.IsDir():
				entry = remoteEntry{name: name, folder: true}
			case info.Mode().IsRegular():
				entry = remoteEntry{name: name, size: info.Size(), modified: info.ModTime()}
			default:
				continue
			}
			if err := kept.add(entry); err != nil {
				return nil, err
			}
		}
		if errors.Is(err, io.EOF) || err == nil && len(infos) == 0 {
			return kept.entries, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func (c *smbShare) open(ctx context.Context, rel string) (io.ReadSeekCloser, time.Time, error) {
	var file *smbFile
	var modified time.Time
	// The file is read, then closed, as long as the session lasts, however
	// the request ends.
	err := c.do(ctx, func(share *smb2.Share, alive context.Context) error {
		f, err := share.WithContext(alive).Open(c.path(rel))
		if err != nil {
			return err
		}
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			f.Close()
			if err == nil {
				err = fs.ErrNotExist
			}
			return err
		}
		file, modified = &smbFile{share: c, file: f, size: info.Size()}, info.ModTime()
		return nil
	})
	if err != nil {
		return nil, time.Time{}, err
	}
	return file, modified, nil
}

// readers are the buffers the files of SMB shares are read through.
var readers = sync.Pool{New: func() any { return bufio.NewReaderSize(nil, readAhead) }}

// smbFile reads a file of an SMB share ahead, readAhead bytes per request
// to the server. Its reads run the SMB client outside do, in the reader's
// goroutine, which no request's handler or scan may stand above: a panic
// of the client fails the read or the close (see smbShare.panicked).
type smbFile struct {
	share *smbShare
	// file is the file the client opened, an *smb2.File.
	file interface {
		io.ReaderAt
		io.Closer
	}
	size   int64
	offset int64
	// reader reads from offset on; nil until read, and after a seek.
	reader *bufio.Reader
}

func (f *smbFile) Read(p []byte) (n int, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			// The buffer's state is not known: it is not given back.
			f.reader = nil
			n, err = 0, f.share.panicked(cause)
		}
	}()
	if f.reader == nil {
		f.reader = readers.Get().(*bufio.Reader)
		f.reader.Reset(io.NewSectionReader(f.file, f.offset, max(f.size-f.offset, 0)))
	}
	n, err = f.reader.Read(p)
	f.offset += int64(n)
	return n, err
}

// Seek only moves the offset: it asks the server nothing.
func (f *smbFile) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += f.offset
	case io.SeekEnd:
		offset += f.size
	}
	if offset < 0 {
		return 0, errors.New("seek before the start of the file")
	}
	if offset != f.offset {
		f.release()
		f.offset = offset
	}
	return offset, nil
}

// release gives the buffer back.
func (f *smbFile) release() {
	if f.reader != nil {
		f.reader.Reset(nil)
		readers.Put(f.reader)
		f.reader = nil
	}
}

func (f *smbFile) Close() (err error) {
	defer func() {
		if cause := recover(); cause != nil {
			err = f.share.panicked(cause)
		}
	}()
	f.release()
	return f.file.Close()
}
