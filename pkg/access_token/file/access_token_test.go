package file

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/cyberark/conjur-authn-k8s-client/pkg/access_token"
	"github.com/cyberark/conjur-authn-k8s-client/pkg/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ProxyHandlerTokenFile struct {
	AccessToken access_token.AccessToken
}

func TestAccessTokenFile(t *testing.T) {
	t.Parallel()
	tempDir := t.TempDir()
	var accessToken, _ = NewAccessToken(filepath.Join(tempDir, "accessTokenFile1"))

	t.Run("Read", func(t *testing.T) {
		dataActual := []byte{'t', 'e', 's', 't'}
		err := accessToken.Write(dataActual)
		assert.NoError(t, err)

		dataExpected, err := accessToken.Read()
		assert.NoError(t, err)

		eq := reflect.DeepEqual(dataActual, dataExpected)
		assert.True(t, eq)

		t.Run("Given an access token's data is empty", func(t *testing.T) {
			accessToken.Data = nil

			_, err := accessToken.Read()
			assert.EqualError(t, err, log.CAKC006)
		})
	})

	t.Run("Write", func(t *testing.T) {

		dataActual := []byte{'t', 'e', 's', 't'}
		accessToken.FilePath = filepath.Join(tempDir, "accessTokenFileWrite1")

		err := accessToken.Write(dataActual)
		assert.NoError(t, err)

		_, err = os.Stat(accessToken.FilePath)
		assert.NoError(t, err)

		dataExpected, _ := accessToken.Read()

		// Confirm data was written
		eq := reflect.DeepEqual(dataActual, dataExpected)
		assert.True(t, eq)

		dataActual = []byte{'t', 'e', 's', 't', '2'}
		err = accessToken.Write(dataActual)
		assert.NoError(t, err)

		_, err = os.Stat(accessToken.FilePath)
		assert.NoError(t, err)

		// TODO: read the content with `os` methods (not with `accessToken`)
		dataExpected, _ = accessToken.Read()
		eq = reflect.DeepEqual(dataActual, dataExpected)
		assert.True(t, eq)

		t.Run("Creates nonexistent directory", func(t *testing.T) {
			accessToken.FilePath = filepath.Join(tempDir, "nonexistent_dir", "accessTokenFileWrite2")
			dataActual := []byte{'d', 'i', 'r', 'e', 'c', 't', 'o', 'r', 'y'}

			err := accessToken.Write(dataActual)
			assert.NoError(t, err)

			_, err = os.Stat(accessToken.FilePath)
			assert.NoError(t, err)

			dataExpected, _ := accessToken.Read()

			// Confirm data was written
			eq := reflect.DeepEqual(dataActual, dataExpected)
			assert.True(t, eq)
		})

		t.Run("Given an access token without data", func(t *testing.T) {
			err := accessToken.Write(nil)

			assert.EqualError(t, err, log.CAKC005)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		dataActual := []byte{'t', 'e', 's', 't'}
		accessToken.FilePath = filepath.Join(tempDir, "accessTokenFileDel1")
		err := accessToken.Write(dataActual)
		assert.NoError(t, err)

		// Read is added here because we want to check later that the contents were deleted from memory successfully
		dataFromRead, err := accessToken.Read()
		assert.NoError(t, err)

		err = accessToken.Delete()
		assert.NoError(t, err)

		_, err = os.Stat(filepath.Join(tempDir, "accessTokenFileDel1"))
		assert.Error(t, err)
		// Both input & output arrays should be cleared from memory
		empty := make([]byte, len(dataActual))
		eq := reflect.DeepEqual(dataActual, empty)
		assert.True(t, eq)
		eq = reflect.DeepEqual(dataFromRead, empty)
		assert.True(t, eq)

		t.Run("Given an access token with no data saved to a file", func(t *testing.T) {
			accessToken.Data = nil
			delFilePath := filepath.Join(tempDir, "accessTokenFileDel2")
			os.Create(delFilePath)
			accessToken.FilePath = delFilePath

			err := accessToken.Delete()
			assert.NoError(t, err)

			// Check that file does not exist
			_, err = os.Stat(delFilePath)
			assert.Error(t, err)
			err = accessToken.Delete()

			assert.Contains(t, err.Error(), log.CAKC002)
		})

		t.Run("Given two instances of the accessToken interface", func(t *testing.T) {
			// Write Data to source interface
			dataActual := []byte{'t', 'e', 's', 't'}
			accessToken.Write(dataActual)

			t.Run("When setting token file location in proxy struct", func(t *testing.T) {
				// Set proxy struct with source interface
				var proxyStruct ProxyHandlerTokenFile
				proxyStruct.AccessToken = accessToken

				// Delete access token from proxy
				err := proxyStruct.AccessToken.Delete()

				assert.NoError(t, err)

				// Returns no data because data in source interface was cleared
				dataExpected, err := accessToken.Read()
				assert.Nil(t, dataExpected)
				assert.EqualError(t, err, log.CAKC006)
			})
		})
	})
}

func listDir(t *testing.T, dir string) []string {
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// Default (opt-out) mode must behave exactly like os.WriteFile.
func TestAccessTokenFileInPlaceWrite(t *testing.T) {
	t.Parallel()

	inode := func(t *testing.T, path string) uint64 {
		info, err := os.Stat(path)
		require.NoError(t, err)
		return info.Sys().(*syscall.Stat_t).Ino
	}

	t.Run("Rewrites the same inode", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "token")
		accessToken, _ := NewAccessToken(path)
		require.NoError(t, accessToken.Write([]byte("one")))
		before := inode(t, path)
		require.NoError(t, accessToken.Write([]byte("two")))

		assert.Equal(t, before, inode(t, path))
		data, _ := os.ReadFile(path)
		assert.Equal(t, "two", string(data))
	})

	t.Run("Leaves no temp file and does not create one", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		accessToken, _ := NewAccessToken(filepath.Join(dir, "token"))
		require.NoError(t, accessToken.Write([]byte("data")))
		assert.Equal(t, []string{"token"}, listDir(t, dir))
	})

	t.Run("Works through a single-file style target without a writable directory", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("directory permissions are not enforced for root")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0644))
		require.NoError(t, os.Chmod(dir, 0555))
		t.Cleanup(func() { os.Chmod(dir, 0755) })

		accessToken, _ := NewAccessToken(path)
		require.NoError(t, accessToken.Write([]byte("new")))
		data, _ := os.ReadFile(path)
		assert.Equal(t, "new", string(data))
	})

	t.Run("Fails with CAKC003 when the file cannot be written", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("file permissions are not enforced for root")
		}
		path := filepath.Join(t.TempDir(), "token")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0444))

		accessToken, _ := NewAccessToken(path)
		assert.EqualError(t, accessToken.Write([]byte("new")), log.CAKC003)
		data, _ := os.ReadFile(path)
		assert.Equal(t, "old", string(data))
	})

	t.Run("Follows a symlink without replacing it", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		link := filepath.Join(dir, "link")
		require.NoError(t, os.WriteFile(target, []byte("old"), 0644))
		require.NoError(t, os.Symlink(target, link))

		accessToken, _ := NewAccessToken(link)
		require.NoError(t, accessToken.Write([]byte("new")))

		info, err := os.Lstat(link)
		require.NoError(t, err)
		assert.NotZero(t, info.Mode()&os.ModeSymlink)
		data, _ := os.ReadFile(target)
		assert.Equal(t, "new", string(data))
	})
}

func TestAccessTokenFileOptions(t *testing.T) {
	t.Parallel()

	t.Run("NewAccessToken without options keeps the in-place writer", func(t *testing.T) {
		t.Parallel()
		accessToken, err := NewAccessToken("token")
		require.NoError(t, err)
		assert.False(t, accessToken.atomic)
	})

	t.Run("WithAtomicWrite selects the atomic writer", func(t *testing.T) {
		t.Parallel()
		accessToken, err := NewAccessToken("token", WithAtomicWrite())
		require.NoError(t, err)
		assert.True(t, accessToken.atomic)
	})
}

// Replacing a token file owned by someone else is allowed but must be visible.
func TestAccessTokenFileTakeover(t *testing.T) {
	t.Parallel()

	run := func(t *testing.T, owner uint32) (warned bool) {
		path := filepath.Join(t.TempDir(), "token")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0644))
		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		accessToken.fileOwner = func(string) (uint32, bool) { return owner, true }
		accessToken.warn = func(string, ...interface{}) { warned = true }

		require.NoError(t, accessToken.Write([]byte("new")))
		data, _ := os.ReadFile(path)
		assert.Equal(t, "new", string(data))
		return warned
	}

	t.Run("Warns when the existing file is owned by another user", func(t *testing.T) {
		t.Parallel()
		assert.True(t, run(t, uint32(os.Geteuid())+1))
	})

	t.Run("Does not warn when the existing file is owned by the client", func(t *testing.T) {
		t.Parallel()
		assert.False(t, run(t, uint32(os.Geteuid())))
	})

	t.Run("Does not warn when there is no existing file", func(t *testing.T) {
		t.Parallel()
		warned := false
		accessToken, _ := NewAccessToken(filepath.Join(t.TempDir(), "token"), WithAtomicWrite())
		accessToken.warn = func(string, ...interface{}) { warned = true }
		require.NoError(t, accessToken.Write([]byte("new")))
		assert.False(t, warned)
	})
}

func TestAccessTokenFileAtomicWrite(t *testing.T) {
	t.Parallel()
	t.Run("Concurrent readers never see empty, short or mixed content", func(t *testing.T) {
		t.Parallel()
		const size = 256 * 1024
		const minWrites = 200
		const maxWrites = 5000
		const minReads = 50
		const readers = 4
		path := filepath.Join(t.TempDir(), "token")
		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		require.NoError(t, accessToken.Write(bytes.Repeat([]byte{'a'}, size)))

		done := make(chan struct{})
		var wg sync.WaitGroup
		var reads int64
		var bad string
		var badMu sync.Mutex
		for r := 0; r < readers; r++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-done:
						return
					default:
					}
					data, err := os.ReadFile(path)
					atomic.AddInt64(&reads, 1)
					problem := ""
					switch {
					case err != nil:
						problem = err.Error()
					case len(data) != size:
						problem = "unexpected length"
					case !bytes.Equal(data, bytes.Repeat(data[:1], size)):
						problem = "mixed content"
					}
					if problem != "" {
						badMu.Lock()
						bad = problem
						badMu.Unlock()
						return
					}
				}
			}()
		}

		// Keep writing until the readers have overlapped with enough writes,
		// so the test cannot pass without the readers actually running.
		for i := 0; i < maxWrites && (i < minWrites || atomic.LoadInt64(&reads) < minReads); i++ {
			require.NoError(t, accessToken.Write(bytes.Repeat([]byte{byte('a' + i%26)}, size)))
			badMu.Lock()
			stop := bad != ""
			badMu.Unlock()
			if stop {
				break
			}
		}
		close(done)
		wg.Wait()
		assert.Empty(t, bad)
		assert.GreaterOrEqual(t, atomic.LoadInt64(&reads), int64(minReads))
	})

	t.Run("Failed write keeps previous content and leaves no temp file", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("old")))

		fakeRename := func(oldpath, newpath string) error { return errors.New("boom") }

		err := accessToken.write([]byte("new"), createTempFile, fakeRename)
		assert.EqualError(t, err, log.CAKC084)

		data, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, "old", string(data))
		assert.Equal(t, []string{"token"}, listDir(t, dir))
	})

	t.Run("No temp files are left after success", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		accessToken, _ := NewAccessToken(filepath.Join(dir, "token"), WithAtomicWrite())
		for i := 0; i < 3; i++ {
			require.NoError(t, accessToken.Write([]byte{byte('a' + i)}))
		}
		assert.Equal(t, []string{"token"}, listDir(t, dir))
	})

	t.Run("Does not fall back to a direct write when rename is not possible", func(t *testing.T) {
		t.Parallel()
		for _, errno := range []syscall.Errno{syscall.EBUSY, syscall.EXDEV, syscall.EPERM, syscall.EACCES} {
			dir := t.TempDir()
			path := filepath.Join(dir, "token")
			accessToken, _ := NewAccessToken(path, WithAtomicWrite())
			require.NoError(t, accessToken.Write([]byte("old")))

			fakeRename := func(oldpath, newpath string) error {
				return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: errno}
			}

			assert.EqualError(t, accessToken.write([]byte("new"), createTempFile, fakeRename), log.CAKC084, errno.Error())
			data, _ := os.ReadFile(path)
			assert.Equal(t, "old", string(data), errno.Error())
			assert.Equal(t, []string{"token"}, listDir(t, dir), errno.Error())
		}
	})

	t.Run("Does not fall back to a direct write when the directory is not writable", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("directory permissions are not enforced for root")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0644))
		require.NoError(t, os.Chmod(dir, 0555))
		t.Cleanup(func() { os.Chmod(dir, 0755) })

		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		assert.EqualError(t, accessToken.Write([]byte("new")), log.CAKC084)
		data, _ := os.ReadFile(path)
		assert.Equal(t, "old", string(data))
	})

	t.Run("Replaces the symlink target and keeps the symlink", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		link := filepath.Join(dir, "link")
		require.NoError(t, os.WriteFile(target, []byte("old"), 0644))
		require.NoError(t, os.Symlink(target, link))

		accessToken, _ := NewAccessToken(link, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("new")))

		fi, err := os.Lstat(link)
		require.NoError(t, err)
		assert.NotZero(t, fi.Mode()&os.ModeSymlink)
		data, _ := os.ReadFile(target)
		assert.Equal(t, "new", string(data))
	})
}

func TestAccessTokenFileAtomicWriteEdgeCases(t *testing.T) {
	t.Parallel()
	t.Run("In-place mode keeps the mode of an existing file", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "token")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0600))

		accessToken, _ := NewAccessToken(path)
		require.NoError(t, accessToken.Write([]byte("new")))

		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
	})

	t.Run("Writes through a dangling absolute symlink and keeps the symlink", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		link := filepath.Join(dir, "link")
		require.NoError(t, os.Symlink(target, link))

		accessToken, _ := NewAccessToken(link, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("new")))

		fi, err := os.Lstat(link)
		require.NoError(t, err)
		assert.NotZero(t, fi.Mode()&os.ModeSymlink)
		data, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, "new", string(data))
		assert.Equal(t, []string{"link", "target"}, listDir(t, dir))
	})

	t.Run("Writes through a dangling relative symlink and keeps the symlink", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		link := filepath.Join(dir, "link")
		require.NoError(t, os.Symlink("target", link))

		accessToken, _ := NewAccessToken(link, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("new")))

		fi, err := os.Lstat(link)
		require.NoError(t, err)
		assert.NotZero(t, fi.Mode()&os.ModeSymlink)
		data, err := os.ReadFile(filepath.Join(dir, "target"))
		require.NoError(t, err)
		assert.Equal(t, "new", string(data))
	})

	t.Run("Writes through a relative symlink to an existing file", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "target"), []byte("old"), 0644))
		link := filepath.Join(dir, "link")
		require.NoError(t, os.Symlink("target", link))

		accessToken, _ := NewAccessToken(link, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("new")))

		fi, err := os.Lstat(link)
		require.NoError(t, err)
		assert.NotZero(t, fi.Mode()&os.ModeSymlink)
		data, _ := os.ReadFile(filepath.Join(dir, "target"))
		assert.Equal(t, "new", string(data))
	})

	t.Run("Fails on a symlink loop and leaves the links untouched", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
		require.NoError(t, os.Symlink(b, a))
		require.NoError(t, os.Symlink(a, b))

		accessToken, _ := NewAccessToken(a, WithAtomicWrite())
		assert.EqualError(t, accessToken.Write([]byte("new")), log.CAKC084)
		for _, p := range []string{a, b} {
			fi, err := os.Lstat(p)
			require.NoError(t, err)
			assert.NotZero(t, fi.Mode()&os.ModeSymlink)
		}
		assert.Equal(t, []string{"a", "b"}, listDir(t, dir))
	})

	t.Run("resolveSymlink reports ELOOP on a symlink loop", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
		require.NoError(t, os.Symlink(b, a))
		require.NoError(t, os.Symlink(a, b))

		_, err := resolveSymlink(a)
		assert.True(t, errors.Is(err, syscall.ELOOP))
	})

	t.Run("Does not fall back to a direct write when the temp file cannot be created", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("old")))

		fakeCreateTemp := func(dir, pattern string, perm os.FileMode) (*os.File, error) {
			return nil, &os.PathError{Op: "open", Path: dir, Err: syscall.EACCES}
		}

		assert.EqualError(t, accessToken.write([]byte("new"), fakeCreateTemp, os.Rename), log.CAKC084)
		data, _ := os.ReadFile(path)
		assert.Equal(t, "old", string(data))
		assert.Equal(t, []string{"token"}, listDir(t, dir))
	})

	t.Run("Removes the temp file and keeps the old content when writing the temp file fails", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("old")))

		fakeCreateTemp := func(dir, pattern string, perm os.FileMode) (*os.File, error) {
			f, err := createTempFile(dir, pattern, perm)
			if err != nil {
				return nil, err
			}
			f.Close() // writes to a closed file fail
			return f, nil
		}

		assert.EqualError(t, accessToken.write([]byte("new"), fakeCreateTemp, os.Rename), log.CAKC084)
		data, _ := os.ReadFile(path)
		assert.Equal(t, "old", string(data))
		assert.Equal(t, []string{"token"}, listDir(t, dir))
	})

	t.Run("Does not fall back on rename errors that are not about rename support", func(t *testing.T) {
		t.Parallel()
		for _, errno := range []syscall.Errno{syscall.ENOSPC, syscall.EROFS, syscall.EISDIR} {
			dir := t.TempDir()
			path := filepath.Join(dir, "token")
			accessToken, _ := NewAccessToken(path, WithAtomicWrite())
			require.NoError(t, os.WriteFile(path, []byte("old"), 0644))

			fakeRename := func(oldpath, newpath string) error {
				return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: errno}
			}

			assert.EqualError(t, accessToken.write([]byte("new"), createTempFile, fakeRename), log.CAKC084, errno.Error())
			data, _ := os.ReadFile(path)
			assert.Equal(t, "old", string(data), errno.Error())
			assert.Equal(t, []string{"token"}, listDir(t, dir), errno.Error())
		}
	})
}

// Not parallel: os.Chdir changes process-global state.
func TestAccessTokenFileBareFilename(t *testing.T) {
	t.Run("Writes to a bare filename in the working directory", func(t *testing.T) {
		dir := t.TempDir()
		wd, err := os.Getwd()
		require.NoError(t, err)
		require.NoError(t, os.Chdir(dir))
		t.Cleanup(func() { os.Chdir(wd) })

		accessToken, _ := NewAccessToken("token", WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("data")))

		data, err := os.ReadFile(filepath.Join(dir, "token"))
		require.NoError(t, err)
		assert.Equal(t, "data", string(data))
		assert.Equal(t, []string{"token"}, listDir(t, dir))
	})
}

// setUmask sets the process-global umask for the test. Tests using it must not
// be parallel.
func setUmask(t *testing.T, mask int) {
	t.Helper()
	old := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(old) })
}

// TestAccessTokenFileUmask is deliberately not parallel (see setUmask).
func TestAccessTokenFileUmask(t *testing.T) {
	for _, tc := range []struct {
		name  string
		umask int
		want  os.FileMode
	}{
		{"umask 077 gives 0600", 0o077, 0600},
		{"umask 022 gives 0644", 0o022, 0644},
	} {
		t.Run("New file: "+tc.name, func(t *testing.T) {
			setUmask(t, tc.umask)
			path := filepath.Join(t.TempDir(), "token")
			accessToken, _ := NewAccessToken(path, WithAtomicWrite())
			require.NoError(t, accessToken.Write([]byte("data")))

			info, err := os.Stat(path)
			require.NoError(t, err)
			assert.Equal(t, tc.want, info.Mode().Perm())
		})
	}

	// Known difference from os.WriteFile, which leaves the mode of an existing
	// file alone: the rewrite replaces the file, so it gets the new-file mode.
	t.Run("Mode of an existing file is not preserved", func(t *testing.T) {
		setUmask(t, 0o022)
		path := filepath.Join(t.TempDir(), "token")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0600))
		require.NoError(t, os.Chmod(path, 0600))
		accessToken, _ := NewAccessToken(path, WithAtomicWrite())
		require.NoError(t, accessToken.Write([]byte("new")))

		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0644), info.Mode().Perm())
	})
}
