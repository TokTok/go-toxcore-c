package tox_test

import (
	"testing"
	"time"

	tox "github.com/TokTok/go-toxcore-c"
	"github.com/TokTok/go-toxcore-c/internal/toxtest"
)

func TestConference(t *testing.T) {
	t.Parallel()
	a, b, fa, _ := toxtest.Friends(t)
	if err := a.SetName("alice"); err != nil {
		t.Fatal(err)
	}
	if err := b.SetName("bob"); err != nil {
		t.Fatal(err)
	}
	ca, err := a.ConferenceNew()
	if err != nil {
		t.Fatal(err)
	}
	if err := ca.SetTitle("tea time"); err != nil {
		t.Fatal(err)
	}
	if err := ca.Invite(fa); err != nil {
		t.Fatal(err)
	}

	var cb tox.Conference
	seen := toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventConferenceInvite:
			if ev.Type != tox.ConferenceTypeText {
				t.Errorf("invited to a %v conference", ev.Type)
			}
			if cb, err = b.ConferenceJoin(ev.Friend, ev.Cookie); err != nil {
				t.Fatal(err)
			}
		case *tox.EventConferenceConnected:
			seen.Mark("connected", x == b && ev.Conference == cb)
		case *tox.EventConferencePeerListChanged:
			seen.Mark("peer list", x == a && ev.Conference == ca)
		case *tox.EventConferencePeerName:
			seen.Mark("alice", x == b && ev.Peer.Conference() == cb && ev.Name == "alice")
			seen.Mark("bob", x == a && ev.Peer.Conference() == ca && ev.Name == "bob")
		}
		return len(seen) == 4
	})

	if title, err := cb.Title(); err != nil || title != "tea time" {
		t.Errorf("title %q, %v", title, err)
	}
	if kind, err := cb.Type(); err != nil || kind != tox.ConferenceTypeText {
		t.Errorf("type %v, %v", kind, err)
	}
	if list := a.ConferenceChatlist(); len(list) != 1 || list[0] != ca {
		t.Errorf("chat list %v", list)
	}
	if count, err := ca.PeerCount(); err != nil || count != 2 {
		t.Fatalf("%d peers, %v", count, err)
	}
	peer := ca.Peer(0)
	if ours, _ := peer.IsOurs(); ours {
		peer = ca.Peer(1)
	}
	if key, err := peer.PublicKey(); err != nil || key != b.PublicKey() {
		t.Errorf("peer key %v, %v", key, err)
	}
	if name, err := peer.Name(); err != nil || name != "bob" {
		t.Errorf("peer name %q, %v", name, err)
	}
	id, ok := cb.ID()
	if !ok {
		t.Error("joined conference has no ID")
	}
	if found, err := a.ConferenceByID(id); err != nil || found != ca {
		t.Errorf("conference by ID %v: %v, %v", id, found, err)
	}
	if parsed, err := tox.ParseConferenceID(id.String()); err != nil || parsed != id {
		t.Errorf("parsed %v, %v", parsed, err)
	}
	if err := cb.SendMessage(tox.MessageTypeNormal, "hi all"); err != nil {
		t.Fatal(err)
	}
	if err := ca.SetTitle("biscuits"); err != nil {
		t.Fatal(err)
	}
	seen = toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventConferenceMessage:
			ours, err := ev.Peer.IsOurs()
			seen.Mark("message", x == a && err == nil && !ours && ev.Peer.Conference() == ca && ev.Message == "hi all")
		case *tox.EventConferenceTitle:
			seen.Mark("title", x == b && ev.Peer.Conference() == cb && ev.Title == "biscuits")
		}
		return len(seen) == 2
	})

	// A peer that goes offline, rather than leaving, stays in the list.
	if err := ca.SetMaxOffline(5); err != nil {
		t.Fatal(err)
	}
	bKey := b.PublicKey()
	b.Close()
	toxtest.Until(t, func() bool {
		toxtest.Iterate(t, []*tox.Tox{a}, func(*tox.Tox, tox.Event) bool { return false })
		count, err := ca.OfflinePeerCount()
		return err == nil && count == 1
	})
	offline := ca.OfflinePeer(0)
	if key, err := offline.PublicKey(); err != nil || key != bKey {
		t.Errorf("offline peer key %v, %v", key, err)
	}
	if name, err := offline.Name(); err != nil || name != "bob" {
		t.Errorf("offline peer name %q, %v", name, err)
	}
	if last, err := offline.LastActive(); err != nil || time.Since(last) > time.Minute {
		t.Errorf("offline peer last active %v, %v", last, err)
	}
	if err := ca.Delete(); err != nil {
		t.Fatal(err)
	}
	if list := a.ConferenceChatlist(); len(list) != 0 {
		t.Errorf("chat list after delete %v", list)
	}
}
