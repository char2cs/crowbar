//go:build !darwin

package watch

import "github.com/fsnotify/fsnotify"

type event = fsnotify.Event
