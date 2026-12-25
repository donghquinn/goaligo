// Package goalimtalktest provides an in-memory [goalimtalk.Sender] for tests
// of code that sends AlimTalk messages.
package goalimtalktest

import (
	"context"
	"strconv"
	"sync"

	goalimtalk "github.com/donghquinn/goaligo"
)

// Recorder is a [goalimtalk.Sender] that validates and stores messages
// instead of sending them. The zero value is ready to use and it is safe for
// concurrent use.
type Recorder struct {
	mu       sync.Mutex
	messages []goalimtalk.Message
	err      error
}

var _ goalimtalk.Sender = (*Recorder)(nil)

// Send validates msg and records a copy of it. It returns the error set by
// [Recorder.FailWith], if any, without recording the message.
func (r *Recorder) Send(ctx context.Context, msg *goalimtalk.Message) (*goalimtalk.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := msg.Validate(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	r.messages = append(r.messages, copyMessage(msg))
	return &goalimtalk.Result{
		MessageID: "test-" + strconv.Itoa(len(r.messages)),
		Accepted:  len(msg.Recipients),
	}, nil
}

// FailWith makes later calls to Send return err. Pass nil to succeed again.
func (r *Recorder) FailWith(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

// Messages returns copies of the messages recorded so far, oldest first.
func (r *Recorder) Messages() []goalimtalk.Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]goalimtalk.Message, 0, len(r.messages))
	for i := range r.messages {
		out = append(out, copyMessage(&r.messages[i]))
	}
	return out
}

// Reset forgets the recorded messages and any error set by FailWith.
func (r *Recorder) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = nil
	r.err = nil
}

// copyMessage deep-copies m so neither caller nor recorder can change the
// other's data.
func copyMessage(m *goalimtalk.Message) goalimtalk.Message {
	out := *m
	out.Recipients = make([]goalimtalk.Recipient, len(m.Recipients))
	for i, rc := range m.Recipients {
		if rc.Buttons != nil {
			rc.Buttons = append([]goalimtalk.Button(nil), rc.Buttons...)
		}
		if rc.Fallback != nil {
			fb := *rc.Fallback
			rc.Fallback = &fb
		}
		out.Recipients[i] = rc
	}
	return out
}
