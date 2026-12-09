package tox_test

import (
	"testing"

	tox "github.com/TokTok/go-toxcore-c"
)

// Check the last error of each type. A type with the wrong C function or a
// missing error gets a different text.
func TestErrorText(t *testing.T) {
	for _, test := range []struct {
		err  error
		want string
	}{
		{tox.ErrNewLoadBadFormat, "tox: new: load bad format"},
		{tox.ErrBootstrapBadPort, "tox: bootstrap: bad port"},
		{tox.ErrSetInfoTooLong, "tox: set info: too long"},
		{tox.ErrGetPortNotBound, "tox: get port: not bound"},
		{tox.ErrFriendAddMalloc, "tox: friend add: malloc"},
		{tox.ErrFriendDeleteFriendNotFound, "tox: friend delete: friend not found"},
		{tox.ErrFriendByPublicKeyNotFound, "tox: friend by public key: not found"},
		{tox.ErrFriendGetPublicKeyFriendNotFound, "tox: friend get public key: friend not found"},
		{tox.ErrFriendGetLastOnlineFriendNotFound, "tox: friend get last online: friend not found"},
		{tox.ErrFriendQueryFriendNotFound, "tox: friend query: friend not found"},
		{tox.ErrSetTypingFriendNotFound, "tox: set typing: friend not found"},
		{tox.ErrFriendSendMessageEmpty, "tox: friend send message: empty"},
		{tox.ErrFriendCustomPacketSendq, "tox: friend custom packet: sendq"},
		{tox.ErrFileControlSendq, "tox: file control: sendq"},
		{tox.ErrFileSeekSendq, "tox: file seek: sendq"},
		{tox.ErrFileGetNotFound, "tox: file get: not found"},
		{tox.ErrFileByIDNotFound, "tox: file by id: not found"},
		{tox.ErrFileSendTooMany, "tox: file send: too many"},
		{tox.ErrFileSendChunkWrongPosition, "tox: file send chunk: wrong position"},
		{tox.ErrEventsIterateMalloc, "tox: events iterate: malloc"},
		{tox.ErrConferenceNewInit, "tox: conference new: init"},
		{tox.ErrConferenceDeleteConferenceNotFound, "tox: conference delete: conference not found"},
		{tox.ErrConferencePeerQueryNoConnection, "tox: conference peer query: no connection"},
		{tox.ErrConferenceSetMaxOfflineConferenceNotFound, "tox: conference set max offline: conference not found"},
		{tox.ErrConferenceInviteNoConnection, "tox: conference invite: no connection"},
		{tox.ErrConferenceJoinFailSend, "tox: conference join: fail send"},
		{tox.ErrConferenceSendMessageFailSend, "tox: conference send message: fail send"},
		{tox.ErrConferenceTitleFailSend, "tox: conference title: fail send"},
		{tox.ErrConferenceGetTypeConferenceNotFound, "tox: conference get type: conference not found"},
		{tox.ErrConferenceByIDNotFound, "tox: conference by id: not found"},
		{tox.ErrGroupNewAnnounce, "tox: group new: announce"},
		{tox.ErrGroupJoinCore, "tox: group join: core"},
		{tox.ErrGroupIsConnectedGroupNotFound, "tox: group is connected: group not found"},
		{tox.ErrGroupDisconnectAlreadyDisconnected, "tox: group disconnect: already disconnected"},
		{tox.ErrGroupLeaveFailSend, "tox: group leave: fail send"},
		{tox.ErrGroupSelfQueryGroupNotFound, "tox: group self query: group not found"},
		{tox.ErrGroupSelfNameSetFailSend, "tox: group self name set: fail send"},
		{tox.ErrGroupSelfStatusSetFailSend, "tox: group self status set: fail send"},
		{tox.ErrGroupPeerQueryPeerNotFound, "tox: group peer query: peer not found"},
		{tox.ErrGroupStateQueryGroupNotFound, "tox: group state query: group not found"},
		{tox.ErrGroupTopicSetDisconnected, "tox: group topic set: disconnected"},
		{tox.ErrGroupByIDNotFound, "tox: group by id: not found"},
		{tox.ErrGroupSendMessageDisconnected, "tox: group send message: disconnected"},
		{tox.ErrGroupSendPrivateMessageDisconnected, "tox: group send private message: disconnected"},
		{tox.ErrGroupSendCustomPacketFailSend, "tox: group send custom packet: fail send"},
		{tox.ErrGroupSendCustomPrivatePacketDisconnected, "tox: group send custom private packet: disconnected"},
		{tox.ErrGroupInviteFriendDisconnected, "tox: group invite friend: disconnected"},
		{tox.ErrGroupInviteAcceptFailSend, "tox: group invite accept: fail send"},
		{tox.ErrGroupSetPasswordDisconnected, "tox: group set password: disconnected"},
		{tox.ErrGroupSetTopicLockDisconnected, "tox: group set topic lock: disconnected"},
		{tox.ErrGroupSetVoiceStateDisconnected, "tox: group set voice state: disconnected"},
		{tox.ErrGroupSetPrivacyStateDisconnected, "tox: group set privacy state: disconnected"},
		{tox.ErrGroupSetPeerLimitDisconnected, "tox: group set peer limit: disconnected"},
		{tox.ErrGroupSetIgnoreSelf, "tox: group set ignore: self"},
		{tox.ErrGroupSetRoleSelf, "tox: group set role: self"},
		{tox.ErrGroupKickPeerSelf, "tox: group kick peer: self"},
	} {
		if got := test.err.Error(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
