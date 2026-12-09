package toxav_test

import (
	"testing"

	"github.com/TokTok/go-toxcore-c/toxav"
)

func TestErrorText(t *testing.T) {
	for _, test := range []struct {
		err  error
		want string
	}{
		{toxav.ErrNewMalloc, "toxav: new: malloc"},
		{toxav.ErrNewMultiple, "toxav: new: multiple"},
		{toxav.ErrCallMalloc, "toxav: call: malloc"},
		{toxav.ErrCallSync, "toxav: call: sync"},
		{toxav.ErrCallFriendNotFound, "toxav: call: friend not found"},
		{toxav.ErrCallFriendNotConnected, "toxav: call: friend not connected"},
		{toxav.ErrCallFriendAlreadyInCall, "toxav: call: friend already in call"},
		{toxav.ErrCallInvalidBitRate, "toxav: call: invalid bit rate"},
		{toxav.ErrAnswerSync, "toxav: answer: sync"},
		{toxav.ErrAnswerCodecInitialization, "toxav: answer: codec initialization"},
		{toxav.ErrAnswerFriendNotFound, "toxav: answer: friend not found"},
		{toxav.ErrAnswerFriendNotCalling, "toxav: answer: friend not calling"},
		{toxav.ErrAnswerInvalidBitRate, "toxav: answer: invalid bit rate"},
		{toxav.ErrCallControlSync, "toxav: call control: sync"},
		{toxav.ErrCallControlFriendNotFound, "toxav: call control: friend not found"},
		{toxav.ErrCallControlFriendNotInCall, "toxav: call control: friend not in call"},
		{toxav.ErrCallControlInvalidTransition, "toxav: call control: invalid transition"},
		{toxav.ErrBitRateSetSync, "toxav: bit rate set: sync"},
		{toxav.ErrBitRateSetInvalidBitRate, "toxav: bit rate set: invalid bit rate"},
		{toxav.ErrBitRateSetFriendNotFound, "toxav: bit rate set: friend not found"},
		{toxav.ErrBitRateSetFriendNotInCall, "toxav: bit rate set: friend not in call"},
		{toxav.ErrSendFrameFriendNotFound, "toxav: send frame: friend not found"},
		{toxav.ErrSendFrameFriendNotInCall, "toxav: send frame: friend not in call"},
		{toxav.ErrSendFrameSync, "toxav: send frame: sync"},
		{toxav.ErrSendFrameInvalid, "toxav: send frame: invalid"},
		{toxav.ErrSendFramePayloadTypeDisabled, "toxav: send frame: payload type disabled"},
		{toxav.ErrSendFrameRTPFailed, "toxav: send frame: rtp failed"},
	} {
		if got := test.err.Error(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
