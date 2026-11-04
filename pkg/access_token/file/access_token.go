package file

import (
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/cyberark/conjur-authn-k8s-client/pkg/log"
)

type AccessToken struct {
	Data     []byte
	FilePath string
}

func NewAccessToken(filePath string) (*AccessToken, error) {
	return &AccessToken{
		Data:     nil,
		FilePath: filePath,
	}, nil
}

func (token AccessToken) Read() ([]byte, error) {
	if token.Data == nil {
		return nil, log.RecordedError(log.CAKC006)
	}

	return token.Data, nil
}

func (token *AccessToken) Write(Data []byte) error {
	return token.write(Data, createTempFile, os.Rename)
}

// write implements Write with the temp file creation and rename operations
// injected, so tests can fake them without shared state.
func (token *AccessToken) write(
	Data []byte,
	createTemp func(dir, pattern string, perm os.FileMode) (*os.File, error),
	renameFile func(oldpath, newpath string) error,
) error {
	if Data == nil {
		return log.RecordedError(log.CAKC005)
	}

	token.Data = Data
	// Write the data to file
	// Create the directory if it doesn't exist
	tokenDir := filepath.Dir(token.FilePath)
	if _, err := os.Stat(tokenDir); os.IsNotExist(err) {
		err = os.MkdirAll(tokenDir, 0755)
		if err != nil {
			// Do not specify the directory in the error message for security reasons
			return log.RecordedError(log.CAKC004)
		}
	}

	err := writeFileAtomic(token.FilePath, token.Data, 0644, createTemp, renameFile)
	if err != nil {
		// Do not specify the file path in the error message for security reasons
		return log.RecordedError(log.CAKC003)
	}

	return nil
}

// writeFileAtomic writes data to a temp file in the same directory as path and
// renames it over path, so concurrent readers see either the old or the new
// content, never an empty or partial file.
//
// If path is an existing symlink (including a dangling one), the symlink
// target is replaced and the link is left in place. The link itself is never
// replaced: if the symlink chain loops (ELOOP) an error is returned and nothing
// is changed, matching os.WriteFile.
//
// If path already exists as a regular file, its permission bits are kept, so
// a file pre-created with a stricter mode (e.g. 0600) is not widened. For a
// new file the mode is perm filtered by the umask, exactly as os.WriteFile. A
// non-regular existing target (e.g. a device or fifo) keeps the os.WriteFile
// behaviour and is written with perm. The rewrite
// replaces the inode: hard links to the token file, ACLs and extended
// attributes are not preserved, and the new file is owned by the user running
// the client.
//
// The temp file is deliberately not fsynced: the token is regenerated every
// few minutes and normally lives on tmpfs, so durability across a crash is
// not needed.
//
// If the atomic path cannot be used (the directory is not writable, or rename
// onto the path is not possible, e.g. a single-file subPath volume mount), it
// falls back to a plain, non-atomic os.WriteFile.
func writeFileAtomic(
	path string,
	data []byte,
	perm os.FileMode,
	createTemp func(dir, pattern string, perm os.FileMode) (*os.File, error),
	renameFile func(oldpath, newpath string) error,
) error {
	path, err := resolveSymlink(path)
	if err != nil {
		return err
	}
	existing := false
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		existing = true
		perm = info.Mode().Perm()
	}

	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	tmp, err := createTemp(dir, "."+base+".tmp-", perm)
	if err != nil {
		log.Debug(log.CAKC084)
		return os.WriteFile(path, data, perm)
	}
	tmpName := tmp.Name()

	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}

	if _, err = tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if existing {
		// Copy the mode exactly, regardless of the umask.
		if err = tmp.Chmod(perm); err != nil {
			cleanup()
			return err
		}
	}
	if err = tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	if err = renameFile(tmpName, path); err != nil {
		os.Remove(tmpName)
		if errors.Is(err, syscall.EBUSY) || errors.Is(err, syscall.EXDEV) ||
			errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
			log.Debug(log.CAKC084)
			return os.WriteFile(path, data, perm)
		}
		return err
	}

	return nil
}

// createTempFile is like os.CreateTemp but creates the file with perm, so the
// kernel applies the umask to it. O_EXCL guarantees a pre-planted file or
// symlink is never opened. The perm parameter is part of the seam (rather than
// a closure) because writeFileAtomic only knows the mode after stat'ing the
// target.
func createTempFile(dir, pattern string, perm os.FileMode) (*os.File, error) {
	for try := 0; ; try++ {
		name := filepath.Join(dir, pattern+strconv.FormatUint(uint64(rand.Uint32()), 10))
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if os.IsExist(err) && try < 10000 {
			continue
		}
		return f, err
	}
}

// maxSymlinkHops bounds how many symlinks are followed before giving up.
const maxSymlinkHops = 40

// resolveSymlink returns the file that path ultimately points to. Unlike
// filepath.EvalSymlinks it also resolves a dangling symlink to its (not yet
// existing) target, so that the link is not replaced by a regular file. If
// the chain of links does not end within maxSymlinkHops it returns ELOOP.
func resolveSymlink(path string) (string, error) {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved, nil
	}
	// EvalSymlinks failed: either path does not exist, or it is a dangling
	// symlink. Follow the links manually, with a bound against loops.
	for i := 0; i < maxSymlinkHops; i++ {
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			return path, nil
		}
		target, err := os.Readlink(path)
		if err != nil {
			return path, nil
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		path = target
	}
	return path, &os.PathError{Op: "open", Path: path, Err: syscall.ELOOP}
}

func (token *AccessToken) Delete() (err error) {
	err = os.Remove(token.FilePath)
	if err != nil {
		// Do not specify the file path in the error message for security reasons
		return log.RecordedError(log.CAKC002)
	}

	// Clear Data
	empty := make([]byte, len(token.Data))
	copy(token.Data, empty)
	token.Data = nil

	return nil
}
