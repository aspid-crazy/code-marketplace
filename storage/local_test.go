package storage_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"cdr.dev/slog"
	"cdr.dev/slog/sloggers/slogtest"
	"github.com/coder/code-marketplace/storage"
	"github.com/coder/code-marketplace/testutil"
)

func localFactory(t *testing.T) testStorage {
	extdir := t.TempDir()
	logger := slogtest.Make(t, &slogtest.Options{IgnoreErrors: true}).Leveled(slog.LevelDebug)
	s, err := storage.NewLocalStorage(&storage.LocalOptions{ExtDir: extdir}, logger)
	require.NoError(t, err)
	return testStorage{
		storage: s,
		dir:     extdir,
		write: func(content []byte, elem ...string) {
			dest := filepath.Join(extdir, filepath.Join(elem...))
			err := os.MkdirAll(filepath.Dir(dest), 0o755)
			require.NoError(t, err)
			err = os.WriteFile(dest, content, 0o644)
			require.NoError(t, err)
		},
		exists: func(elem ...string) bool {
			_, err := os.Stat(filepath.Join(extdir, filepath.Join(elem...)))
			return err == nil
		},
	}
}

// The local storage dates a version by when its manifest was written: the
// newest version gives the last update, the oldest the first publication.
func TestLocalDates(t *testing.T) {
	t.Parallel()

	f := localFactory(t)
	ext := testutil.Extensions[0]
	older := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	newer := time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)
	stamps := map[string]time.Time{"1.0.0": older, "2.0.0": newer}
	for _, version := range []storage.Version{{Version: "1.0.0"}, {Version: "2.0.0"}} {
		f.write(testutil.ConvertExtensionToManifestBytes(t, ext, version), ext.Publisher, ext.Name, version.String(), "extension.vsixmanifest")
		path := filepath.Join(f.dir, ext.Publisher, ext.Name, version.String(), "extension.vsixmanifest")
		require.NoError(t, os.Chtimes(path, stamps[version.Version], stamps[version.Version]))
	}

	var walked *storage.VSIXManifest
	err := f.storage.WalkExtensions(context.Background(), func(manifest *storage.VSIXManifest, _ []storage.Version) error {
		walked = manifest
		return nil
	})
	require.NoError(t, err)
	require.NotNil(t, walked)
	require.Equal(t, [2]time.Time{newer, older}, [2]time.Time{walked.Added, walked.FirstAdded})

	manifest, err := f.storage.Manifest(context.Background(), ext.Publisher, ext.Name, storage.Version{Version: "1.0.0"})
	require.NoError(t, err)
	require.Equal(t, older, manifest.Added)
}
