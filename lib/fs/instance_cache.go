// Copyright (C) 2027 The Syncthing Authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

import (
	"reflect"
	"runtime"
	"strings"
	"sync"
	"weak"
)

// The instance cache caches Filesystem instances
var globalInstanceCache weakCache[instanceCacheKey, cachedFilesystem]

type cachedFilesystem struct {
	Filesystem
}

func (f *cachedFilesystem) underlying() (Filesystem, bool) {
	return f.Filesystem, true
}

type instanceCacheKey struct {
	fsType  FilesystemType
	uri     string
	opts    string
	mtimeDB reflect.Value
}

func newInstanceCacheKey(fsType FilesystemType, uri string, opts []Option) instanceCacheKey {
	var optsStr strings.Builder
	var mtimeDB reflect.Value
	for _, o := range opts {
		optsStr.WriteString(o.String())
		optsStr.WriteRune(0)
	}
	return instanceCacheKey{
		fsType:  fsType,
		uri:     uri,
		opts:    optsStr.String(),
		mtimeDB: mtimeDB,
	}
}

// weakCache is a generic weak key-value cache
type weakCache[K comparable, V any] struct {
	mut     sync.Mutex
	entries map[K]weak.Pointer[V]
}

func (i *weakCache[K, V]) Get(key K) (*V, bool) {
	i.mut.Lock()
	ptr := i.entries[key]
	i.mut.Unlock()
	if fs := ptr.Value(); fs != nil {
		return fs, true
	}

	return nil, false
}

func (i *weakCache[K, V]) Set(key K, fs *V) {
	ptr := weak.Make(fs)
	i.mut.Lock()
	if i.entries == nil {
		i.entries = make(map[K]weak.Pointer[V])
	}
	i.entries[key] = ptr
	i.mut.Unlock()

	runtime.AddCleanup(fs, func(key K) {
		// A later lookup may already have replaced this expired entry.
		i.mut.Lock()
		if i.entries[key] == ptr {
			delete(i.entries, key)
		}
		i.mut.Unlock()
	}, key)
}
