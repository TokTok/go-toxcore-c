package tox_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	tox "github.com/TokTok/go-toxcore-c"
	"github.com/TokTok/go-toxcore-c/internal/toxtest"
)

func TestFriendsTalk(t *testing.T) {
	t.Parallel()
	a, b, fa, fb := toxtest.Friends(t)

	id, err := fa.SendMessage(tox.MessageTypeAction, "waves")
	if err != nil {
		t.Fatal(err)
	}
	got, receipt := false, false
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventFriendMessage:
			got = ev.Friend == fb && ev.Type == tox.MessageTypeAction && ev.Message == "waves"
		case *tox.EventFriendReadReceipt:
			receipt = ev.Friend == fa && ev.MessageID == id
		}
		return got && receipt
	})

	data := bytes.Repeat([]byte("0123456789"), 300)
	sent, err := fa.FileSend(tox.FileKindData, uint64(len(data)), nil, "digits.txt")
	if err != nil {
		t.Fatal(err)
	}
	var received []byte
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventFileRecv:
			if ev.File.Friend() != fb || ev.Filename != "digits.txt" || ev.FileSize != uint64(len(data)) {
				t.Errorf("got offer %+v", ev)
			}
			if err := ev.File.Control(tox.FileControlResume); err != nil {
				t.Fatal(err)
			}
		case *tox.EventFileChunkRequest:
			if ev.File != sent {
				t.Errorf("chunk request for %v, not %v", ev.File, sent)
			}
			if ev.Length > 0 {
				chunk := data[ev.Position : ev.Position+uint64(ev.Length)]
				if err := ev.File.SendChunk(ev.Position, chunk); err != nil {
					t.Fatal(err)
				}
			}
		case *tox.EventFileRecvChunk:
			if ev.Position != uint64(len(received)) {
				t.Fatalf("chunk at %d after %d bytes", ev.Position, len(received))
			}
			received = append(received, ev.Data...)
			return len(ev.Data) == 0
		}
		return false
	})
	if !bytes.Equal(received, data) {
		t.Errorf("received %d bytes, not the %d sent", len(received), len(data))
	}
}

func TestSavedataKeepsIdentity(t *testing.T) {
	a, b := toxtest.New(t, nil), toxtest.New(t, nil)
	if err := a.SetName("alice"); err != nil {
		t.Fatal(err)
	}
	if err := a.SetStatusMessage("here"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.FriendAddNoRequest(b.PublicKey()); err != nil {
		t.Fatal(err)
	}

	opts := tox.DefaultOptions()
	opts.SavedataType = tox.SavedataTypeToxSave
	opts.SavedataData = a.Savedata()
	restored := toxtest.New(t, opts)

	if restored.PublicKey() != a.PublicKey() || restored.Address() != a.Address() {
		t.Errorf("restored %v, not %v", restored.Address(), a.Address())
	}
	if restored.Name() != "alice" || restored.StatusMessage() != "here" {
		t.Errorf("restored %q, %q", restored.Name(), restored.StatusMessage())
	}
	friends := restored.FriendList()
	if len(friends) != 1 {
		t.Fatalf("restored %d friends", len(friends))
	}
	if key, err := friends[0].PublicKey(); err != nil || key != b.PublicKey() {
		t.Errorf("restored friend %v, %v", key, err)
	}
}

func TestErrors(t *testing.T) {
	x := toxtest.New(t, nil)

	err := x.SetName(strings.Repeat("x", 1000))
	if !errors.Is(err, tox.ErrSetInfoTooLong) {
		t.Errorf("long name: %v", err)
	}
	if err.Error() != "tox: set info: too long" {
		t.Errorf("message %q", err)
	}

	if _, err := x.Friend(7).SendMessage(tox.MessageTypeNormal, "hi"); err != tox.ErrFriendSendMessageFriendNotFound {
		t.Errorf("unknown friend: %v", err)
	}
	if _, err := x.FriendAdd(x.Address(), "hi"); err != tox.ErrFriendAddOwnKey {
		t.Errorf("own address: %v", err)
	}

	address, err := tox.ParseAddress(strings.ToLower(x.Address().String()))
	if err != nil || address != x.Address() {
		t.Errorf("parsed %v, %v", address, err)
	}
	if _, err := tox.ParsePublicKey("ABCD"); err == nil {
		t.Error("parsed a short public key")
	}
}

func TestDefaultOptions(t *testing.T) {
	want := tox.Options{
		IPv6Enabled:             true,
		UDPEnabled:              true,
		LocalDiscoveryEnabled:   true,
		DHTAnnouncementsEnabled: true,
		HolePunchingEnabled:     true,
	}
	if got := tox.DefaultOptions(); !reflect.DeepEqual(*got, want) {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

func TestNewErrors(t *testing.T) {
	for _, test := range []struct {
		set  func(*tox.Options)
		want error
	}{
		{func(o *tox.Options) { o.ProxyType = 7 }, tox.ErrNewProxyBadType},
		{func(o *tox.Options) { o.ProxyType = tox.ProxyTypeSOCKS5 }, tox.ErrNewProxyBadPort},
		{func(o *tox.Options) {
			o.ProxyType, o.ProxyHost, o.ProxyPort = tox.ProxyTypeHTTP, "proxy.example", 8080
			o.ExperimentalDisableDNS = true
		}, tox.ErrNewProxyBadHost},
		{func(o *tox.Options) {
			o.SavedataType, o.SavedataData = tox.SavedataTypeSecretKey, []byte("short")
		}, tox.ErrNewLoadBadFormat},
	} {
		opts := tox.DefaultOptions()
		test.set(opts)
		if x, err := tox.New(opts); err != test.want {
			if err == nil {
				x.Close()
			}
			t.Errorf("%+v: got %v, want %v", opts, err, test.want)
		}
	}
}

func TestSelf(t *testing.T) {
	opts := tox.DefaultOptions()
	opts.StartPort, opts.EndPort = 33600, 33699
	x := toxtest.New(t, opts)

	// The address ends with the nospam and a 2 byte checksum.
	x.SetNospam(0x12345678)
	address := x.Address()
	if x.Nospam() != 0x12345678 || !bytes.Equal(address[len(address)-6:len(address)-2], []byte{0x12, 0x34, 0x56, 0x78}) {
		t.Errorf("nospam %x in %v", x.Nospam(), address)
	}
	x.SetStatus(tox.UserStatusBusy)
	if x.Status() != tox.UserStatusBusy {
		t.Errorf("status %v", x.Status())
	}
	if port, err := x.UDPPort(); err != nil || port < opts.StartPort || port > opts.EndPort {
		t.Errorf("UDP port %d, %v", port, err)
	}
	if _, err := x.TCPPort(); err != tox.ErrGetPortNotBound {
		t.Errorf("TCP port: %v", err)
	}
	if id, err := tox.ParseDhtID(x.DhtID().String()); err != nil || id != x.DhtID() {
		t.Errorf("parsed %v, %v", id, err)
	}

	opts = tox.DefaultOptions()
	key := x.SecretKey()
	opts.SavedataType, opts.SavedataData = tox.SavedataTypeSecretKey, key[:]
	if restored := toxtest.New(t, opts); restored.PublicKey() != x.PublicKey() {
		t.Errorf("secret key gave %v, not %v", restored.PublicKey(), x.PublicKey())
	}
}

func TestSelfConnects(t *testing.T) {
	t.Parallel()
	a, b := toxtest.Pair(t)
	online := map[*tox.Tox]bool{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		if ev, ok := ev.(*tox.EventSelfConnectionStatus); ok {
			online[x] = ev.ConnectionStatus != tox.ConnectionNone
		}
		return online[a] && online[b]
	})
}

func TestHashData(t *testing.T) {
	if h := tox.HashData([]byte("abc")); h.String() != "BA7816BF8F01CFEA414140DE5DAE2223B00361A396177A9CB410FF61F20015AD" {
		t.Errorf("hash %v", h)
	}
}

func TestConcurrentUse(t *testing.T) {
	x := toxtest.New(t, nil)
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				if i == 0 {
					if _, err := x.Iterate(); err != nil {
						t.Error(err)
					}
				} else if err := x.SetName(strings.Repeat("n", i)); err != nil {
					t.Error(err)
				}
				_ = x.Name()
			}
		}()
	}
	wg.Wait()
}

func TestClose(t *testing.T) {
	x := toxtest.New(t, nil)
	x.Close()
	x.Close()
	defer func() {
		if recover() == nil {
			t.Error("a closed Tox didn't panic")
		}
	}()
	x.Name()
}
