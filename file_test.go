package tox_test

import (
	"bytes"
	"slices"
	"testing"

	tox "github.com/TokTok/go-toxcore-c"
	"github.com/TokTok/go-toxcore-c/internal/toxtest"
)

func TestFileControl(t *testing.T) {
	t.Parallel()
	a, b, fa, fb := toxtest.Friends(t)

	data := bytes.Repeat([]byte("0123456789"), 300)
	id := tox.FileID(tox.HashData(data))
	sent, err := fa.FileSend(tox.FileKindAvatar, uint64(len(data)), &id, "avatar.png")
	if err != nil {
		t.Fatal(err)
	}
	if found, err := fa.FileByID(id); err != nil || found != sent {
		t.Errorf("sent file by ID: %v, %v", found, err)
	}

	// Start at 100, pause after the first chunk, and cancel once the sender
	// sees the pause. The sender only sends the first chunk, so the transfer
	// is still going when we pause.
	const start = 100
	var received tox.File
	paused := false
	var controls []tox.FileControl
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventFileRecv:
			received = ev.File
			if ev.Kind != tox.FileKindAvatar {
				t.Errorf("got a %v", ev.Kind)
			}
			if got, err := ev.File.FileID(); err != nil || got != id {
				t.Errorf("file ID %v, %v", got, err)
			}
			if found, err := fb.FileByID(id); err != nil || found != ev.File {
				t.Errorf("received file by ID: %v, %v", found, err)
			}
			if err := ev.File.Seek(start); err != nil {
				t.Fatal(err)
			}
			if err := ev.File.Control(tox.FileControlResume); err != nil {
				t.Fatal(err)
			}
		case *tox.EventFileChunkRequest:
			if ev.Position == start {
				if err := ev.File.SendChunk(ev.Position, data[ev.Position:ev.Position+uint64(ev.Length)]); err != nil {
					t.Fatal(err)
				}
			}
		case *tox.EventFileRecvChunk:
			if !paused {
				if ev.Position != start {
					t.Errorf("first chunk at %d", ev.Position)
				}
				if err := ev.File.Control(tox.FileControlPause); err != nil {
					t.Fatal(err)
				}
				paused = true
			}
		case *tox.EventFileRecvControl:
			if ev.File != sent {
				t.Errorf("control for %v, not %v", ev.File, sent)
			}
			controls = append(controls, ev.Control)
			if ev.Control == tox.FileControlPause {
				if err := received.Control(tox.FileControlCancel); err != nil {
					t.Fatal(err)
				}
			}
			return ev.Control == tox.FileControlCancel
		}
		return false
	})
	want := []tox.FileControl{tox.FileControlResume, tox.FileControlPause, tox.FileControlCancel}
	if !slices.Equal(controls, want) {
		t.Errorf("sender saw %v, not %v", controls, want)
	}
}
