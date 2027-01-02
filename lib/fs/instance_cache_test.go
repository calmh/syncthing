// Copyright (C) 2027 The Syncthing Authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

import (
	"runtime"
	"testing"
)

func TestInstanceCache(t *testing.T) {
	root := t.TempDir()
	first := NewFilesystem(FilesystemTypeBasic, root)

	if got := NewFilesystem(FilesystemTypeBasic, t.TempDir()); got == first {
		t.Error("different roots shared a filesystem")
	}
	if got := NewFilesystem(FilesystemTypeBasic, root, &OptionDetectCaseConflicts{}); got == first {
		t.Error("different options shared a filesystem")
	}

	// The caller still holds first, so a GC should leave its cache entry live.
	runtime.GC()
	if got := NewFilesystem(FilesystemTypeBasic, root); got != first {
		t.Error("identical arguments did not reuse the live filesystem after GC")
	}
}

func TestInstanceCacheMtime(t *testing.T) {
	root := t.TempDir()
	db := make(mapStore)
	first := NewFilesystem(FilesystemTypeBasic, root, NewMtimeOption(db, "a"))
	for name, opt := range map[string]Option{
		"database":         NewMtimeOption(make(mapStore), "a"),
		"folder":           NewMtimeOption(db, "b"),
		"case sensitivity": NewMtimeOption(db, "a", WithCaseInsensitivity(true)),
	} {
		if got := NewFilesystem(FilesystemTypeBasic, root, opt); got == first {
			t.Errorf("shared filesystem despite different %s", name)
		}
	}
	if got := NewFilesystem(FilesystemTypeBasic, root, NewMtimeOption(db, "a")); got != first {
		t.Error("equivalent mtime options did not reuse the filesystem")
	}
}
