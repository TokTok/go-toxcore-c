package tox_test

import (
	"bytes"
	"slices"
	"testing"

	tox "github.com/TokTok/go-toxcore-c"
	"github.com/TokTok/go-toxcore-c/internal/toxtest"
)

func TestGroup(t *testing.T) {
	t.Parallel()
	a, b, fa, _ := toxtest.Friends(t)
	ga, err := a.GroupNew(tox.GroupPrivacyStatePrivate, "lounge", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if err := ga.InviteFriend(fa); err != nil {
		t.Fatal(err)
	}

	// Group messages only go to peers we are connected to, so both wait to
	// see the other join.
	var gb tox.Group
	var bob, alice tox.GroupPeer
	seen := toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventGroupInvite:
			if ev.GroupName != "lounge" {
				t.Errorf("invited to %q", ev.GroupName)
			}
			if gb, err = b.GroupInviteAccept(ev.Friend, ev.InviteData, "bob", ""); err != nil {
				t.Fatal(err)
			}
		case *tox.EventGroupPeerJoin:
			name, err := ev.Peer.Name()
			if err != nil {
				t.Fatal(err)
			}
			if x == a && ev.Peer.Group() == ga && name == "bob" {
				bob = ev.Peer
				seen.Mark("bob", true)
			}
			if x == b && ev.Peer.Group() == gb && name == "alice" {
				alice = ev.Peer
				seen.Mark("alice", true)
			}
		}
		return len(seen) == 2
	})

	if name, err := gb.Name(); err != nil || name != "lounge" {
		t.Errorf("group name %q, %v", name, err)
	}
	chatID, err := ga.ChatID()
	if err != nil {
		t.Fatal(err)
	}
	if id, err := gb.ChatID(); err != nil || id != chatID {
		t.Errorf("chat ID %v, %v", id, err)
	}
	if parsed, err := tox.ParseGroupChatID(chatID.String()); err != nil || parsed != chatID {
		t.Errorf("parsed %v, %v", parsed, err)
	}
	if found, err := a.GroupByID(chatID); err != nil || found != ga {
		t.Errorf("group by ID: %v, %v", found, err)
	}
	if list := a.GroupList(); len(list) != 1 || list[0] != ga {
		t.Errorf("group list %v", list)
	}
	if connected, err := gb.IsConnected(); err != nil || !connected {
		t.Errorf("connected %v, %v", connected, err)
	}
	if role, err := ga.SelfRole(); err != nil || role != tox.GroupRoleFounder {
		t.Errorf("own role %v, %v", role, err)
	}
	if role, err := bob.Role(); err != nil || role != tox.GroupRoleUser {
		t.Errorf("bob's role %v, %v", role, err)
	}
	if connection, err := bob.ConnectionStatus(); err != nil || connection == tox.ConnectionNone {
		t.Errorf("bob's connection %v, %v", connection, err)
	}
	ownKey, err := gb.SelfPublicKey()
	if err != nil {
		t.Fatal(err)
	}
	if key, err := bob.PublicKey(); err != nil || key != ownKey {
		t.Errorf("bob's key %v, %v", key, err)
	}
	self, err := gb.SelfPeer()
	if err != nil {
		t.Fatal(err)
	}
	if name, err := self.Name(); err != nil || name != "bob" {
		t.Errorf("own peer's name %q, %v", name, err)
	}

	// Bob talks.
	if err := gb.SelfSetName("robert"); err != nil {
		t.Fatal(err)
	}
	if err := gb.SelfSetStatus(tox.UserStatusAway); err != nil {
		t.Fatal(err)
	}
	if _, err := gb.SendMessage(tox.MessageTypeNormal, "hello all"); err != nil {
		t.Fatal(err)
	}
	if _, err := alice.SendPrivateMessage(tox.MessageTypeAction, "waves"); err != nil {
		t.Fatal(err)
	}
	packet, private := []byte("all"), []byte("you")
	if err := gb.SendCustomPacket(true, packet); err != nil {
		t.Fatal(err)
	}
	if err := alice.SendCustomPrivatePacket(true, private); err != nil {
		t.Fatal(err)
	}
	seen = toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventGroupPeerName:
			seen.Mark("name", ev.Peer == bob && ev.Name == "robert")
		case *tox.EventGroupPeerStatus:
			seen.Mark("status", ev.Peer == bob && ev.Status == tox.UserStatusAway)
		case *tox.EventGroupMessage:
			seen.Mark("message", ev.Peer == bob && ev.MessageType == tox.MessageTypeNormal && ev.Message == "hello all")
		case *tox.EventGroupPrivateMessage:
			seen.Mark("private message", ev.Peer == bob && ev.MessageType == tox.MessageTypeAction && ev.Message == "waves")
		case *tox.EventGroupCustomPacket:
			seen.Mark("packet", ev.Peer == bob && bytes.Equal(ev.Data, packet))
		case *tox.EventGroupCustomPrivatePacket:
			seen.Mark("private packet", ev.Peer == bob && bytes.Equal(ev.Data, private))
		}
		return len(seen) == 6
	})
	if name, err := gb.SelfName(); err != nil || name != "robert" {
		t.Errorf("own name %q, %v", name, err)
	}
	if status, err := gb.SelfStatus(); err != nil || status != tox.UserStatusAway {
		t.Errorf("own status %v, %v", status, err)
	}
	if status, err := bob.Status(); err != nil || status != tox.UserStatusAway {
		t.Errorf("bob's status %v, %v", status, err)
	}

	// Alice changes the group.
	if err := ga.SetTopic("tea"); err != nil {
		t.Fatal(err)
	}
	if err := ga.SetPassword("secret"); err != nil {
		t.Fatal(err)
	}
	if err := ga.SetTopicLock(tox.GroupTopicLockDisabled); err != nil {
		t.Fatal(err)
	}
	if err := ga.SetVoiceState(tox.GroupVoiceStateModerator); err != nil {
		t.Fatal(err)
	}
	if err := ga.SetPrivacyState(tox.GroupPrivacyStatePublic); err != nil {
		t.Fatal(err)
	}
	if err := ga.SetPeerLimit(10); err != nil {
		t.Fatal(err)
	}
	seen = toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventGroupTopic:
			seen.Mark("topic", x == b && ev.Peer == alice && ev.Topic == "tea")
		case *tox.EventGroupPassword:
			seen.Mark("password", x == b && ev.Group == gb && ev.Password == "secret")
		case *tox.EventGroupTopicLock:
			seen.Mark("topic lock", x == b && ev.Group == gb && ev.TopicLock == tox.GroupTopicLockDisabled)
		case *tox.EventGroupVoiceState:
			seen.Mark("voice state", x == b && ev.Group == gb && ev.VoiceState == tox.GroupVoiceStateModerator)
		case *tox.EventGroupPrivacyState:
			seen.Mark("privacy state", x == b && ev.Group == gb && ev.PrivacyState == tox.GroupPrivacyStatePublic)
		case *tox.EventGroupPeerLimit:
			seen.Mark("peer limit", x == b && ev.Group == gb && ev.PeerLimit == 10)
		}
		return len(seen) == 6
	})
	if topic, err := gb.Topic(); err != nil || topic != "tea" {
		t.Errorf("topic %q, %v", topic, err)
	}
	if password, err := gb.Password(); err != nil || password != "secret" {
		t.Errorf("password %q, %v", password, err)
	}
	if lock, err := gb.TopicLock(); err != nil || lock != tox.GroupTopicLockDisabled {
		t.Errorf("topic lock %v, %v", lock, err)
	}
	if state, err := gb.VoiceState(); err != nil || state != tox.GroupVoiceStateModerator {
		t.Errorf("voice state %v, %v", state, err)
	}
	if state, err := gb.PrivacyState(); err != nil || state != tox.GroupPrivacyStatePublic {
		t.Errorf("privacy state %v, %v", state, err)
	}
	if limit, err := gb.PeerLimit(); err != nil || limit != 10 {
		t.Errorf("peer limit %d, %v", limit, err)
	}

	// Alice makes Bob a moderator, takes it back, and kicks him out.
	if err := bob.SetIgnore(true); err != nil {
		t.Fatal(err)
	}
	if err := bob.SetRole(tox.GroupRoleModerator); err != nil {
		t.Fatal(err)
	}
	var mods []tox.GroupModEvent
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventGroupModeration:
			if x != b {
				break
			}
			if ev.Group != gb || ev.Source != alice || ev.Target != self {
				t.Errorf("moderation %+v", ev)
			}
			mods = append(mods, ev.ModType)
			switch ev.ModType {
			case tox.GroupModEventModerator:
				if err := bob.SetRole(tox.GroupRoleUser); err != nil {
					t.Fatal(err)
				}
			case tox.GroupModEventUser:
				if err := bob.Kick(); err != nil {
					t.Fatal(err)
				}
			}
		case *tox.EventGroupPeerExit:
			if x == a && ev.Peer == bob && ev.ExitType != tox.GroupExitTypeKick {
				t.Errorf("bob left: %+v", ev)
			}
		}
		return len(mods) == 3
	})
	want := []tox.GroupModEvent{tox.GroupModEventModerator, tox.GroupModEventUser, tox.GroupModEventKick}
	if !slices.Equal(mods, want) {
		t.Errorf("bob saw %v, not %v", mods, want)
	}
	if connected, err := gb.IsConnected(); err != nil || connected {
		t.Errorf("kicked, connected %v, %v", connected, err)
	}
	if err := gb.Disconnect(); err != tox.ErrGroupDisconnectAlreadyDisconnected {
		t.Errorf("disconnect after kick: %v", err)
	}
}

func TestGroupJoin(t *testing.T) {
	t.Parallel()
	a, b := toxtest.Pair(t)
	ga, err := a.GroupNew(tox.GroupPrivacyStatePublic, "lounge", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if err := ga.SetPassword("secret"); err != nil {
		t.Fatal(err)
	}
	chatID, err := ga.ChatID()
	if err != nil {
		t.Fatal(err)
	}
	gb, err := b.GroupJoin(chatID, "bob", "guess")
	if err != nil {
		t.Fatal(err)
	}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		fail, ok := ev.(*tox.EventGroupJoinFail)
		return ok && fail.Group == gb && fail.FailType == tox.GroupJoinFailInvalidPassword
	})

	// Joining a group we have tries again, with the new password.
	if again, err := b.GroupJoin(chatID, "bob", "secret"); err != nil || again != gb {
		t.Fatalf("joined again as %v, %v", again, err)
	}
	var bob tox.GroupPeer
	seen := toxtest.Seen{}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		switch ev := ev.(type) {
		case *tox.EventGroupSelfJoin:
			seen.Mark("self join", x == b && ev.Group == gb)
		case *tox.EventGroupPeerJoin:
			if x == a && ev.Peer.Group() == ga {
				bob = ev.Peer
				seen.Mark("bob", true)
			}
			seen.Mark("alice", x == b && ev.Peer.Group() == gb)
		}
		return len(seen) == 3
	})
	if err := gb.Leave("bye"); err != nil {
		t.Fatal(err)
	}
	toxtest.Run(t, []*tox.Tox{a, b}, func(x *tox.Tox, ev tox.Event) bool {
		exit, ok := ev.(*tox.EventGroupPeerExit)
		return ok && exit.Peer == bob && exit.ExitType == tox.GroupExitTypeQuit && exit.Name == "bob" && exit.PartMessage == "bye"
	})
}
