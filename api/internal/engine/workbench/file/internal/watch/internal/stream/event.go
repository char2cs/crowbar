//go:build !darwin

package stream

import "github.com/fsnotify/fsnotify"

type Event = fsnotify.Event
