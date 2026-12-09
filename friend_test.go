package tox_test

import (
	"bytes"
	"testing"
	"time"

	tox "github.com/TokTok/go-toxcore-c"
	"github.com/TokTok/go-toxcore-c/internal/toxtest"
)

func TestFriendInfo(t *testing.T) {
	t.Parallel()
	a, b, fa, fb := toxtest.Friends(t)

	if err := b.SetName("bob"); err != nil {
		t.Fatal(err)
	}
	if err := b.SetStatusMessage("busy"); err != nil {
		t.Fatal(err)
	}
	b.SetStatus(tox.UserStatusBusy)
	if err := fb.SetTyping(true); err != nil {
		t.Fatal(err)
	}
	lossy, lossless := []byte{200, 1, 2}, []byte{160, 3, 4}
	if err := fb.SendLossyPacket(lossy); err != nil {
		t.Fatal(err)
	}
	if err := fb.SendLosslessPacket(lossless); err != nil {
		t.Fatal(err)
	}

	seen := toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventFriendName:
			seen.Mark("name", ev.Friend == fa && ev.Name == "bob")
		case *tox.EventFriendStatusMessage:
			seen.Mark("status message", ev.Friend == fa && ev.Message == "busy")
		case *tox.EventFriendStatus:
			seen.Mark("status", ev.Friend == fa && ev.Status == tox.UserStatusBusy)
		case *tox.EventFriendTyping:
			seen.Mark("typing", ev.Friend == fa && ev.Typing)
		case *tox.EventFriendLossyPacket:
			seen.Mark("lossy", ev.Friend == fa && bytes.Equal(ev.Data, lossy))
		case *tox.EventFriendLosslessPacket:
			seen.Mark("lossless", ev.Friend == fa && bytes.Equal(ev.Data, lossless))
		}
		return len(seen) == 6
	})

	if name, err := fa.Name(); err != nil || name != "bob" {
		t.Errorf("name %q, %v", name, err)
	}
	if message, err := fa.StatusMessage(); err != nil || message != "busy" {
		t.Errorf("status message %q, %v", message, err)
	}
	if last, err := fa.LastOnline(); err != nil || time.Since(last) > time.Minute {
		t.Errorf("last online %v, %v", last, err)
	}

	if found, err := a.FriendByPublicKey(b.PublicKey()); err != nil || found != fa {
		t.Errorf("friend by public key: %v, %v", found, err)
	}
	if !fa.Exists() {
		t.Error("friend doesn't exist")
	}
	if err := fa.Delete(); err != nil {
		t.Fatal(err)
	}
	if fa.Exists() || len(a.FriendList()) != 0 {
		t.Error("deleted friend still exists")
	}
	if _, err := a.FriendByPublicKey(b.PublicKey()); err != tox.ErrFriendByPublicKeyNotFound {
		t.Errorf("deleted friend by public key: %v", err)
	}
}
