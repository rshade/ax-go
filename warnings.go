package ax

import (
	"bytes"
	"context"
	"io"

	"github.com/spf13/cobra"

	"github.com/rshade/ax-go/contract"
)

// warningState is the per-Execute record of warnings and, when --strict is
// set, the held stdout. The pointer lives on the command context.
type warningState struct {
	warnings []Warning
	strict   bool
	buf      *bytes.Buffer
	real     io.Writer
	// release puts back the stdout writer --strict replaced. Execute defers
	// it so the next call on this command tree writes to the writer that call
	// installed, not to the discarded buffer.
	release func()
}

type warningStateKey struct{}

func withWarningState(ctx context.Context) context.Context {
	return context.WithValue(ctx, warningStateKey{}, &warningState{})
}

func warningStateFrom(ctx context.Context) *warningState {
	state, _ := ctx.Value(warningStateKey{}).(*warningState)
	return state
}

// hold marks the run strict and buffers cmd's stdout until flush. Only the
// first call per run takes effect: a subcommand hook may call its parent's
// hook, which runs Execute's setup twice, and a second hold would take the
// first buffer for the real writer and lose the payload.
func (s *warningState) hold(cmd *cobra.Command) {
	if s == nil || s.buf != nil {
		return
	}
	s.strict = true
	// OutOrStdout walks to the parent when this command has no writer of its
	// own. Remember that so restore clears the local writer instead of pinning
	// this call's parent writer onto the command.
	held := holdStdout(cmd)
	s.real = cmd.OutOrStdout()
	s.buf = &bytes.Buffer{}
	cmd.SetOut(s.buf)
	s.release = held.restore
}

// restoreOut returns a command stdout writer that --strict replaced.
func (s *warningState) restoreOut() {
	if s == nil || s.release == nil {
		return
	}
	s.release()
	s.release = nil
}

// flush writes held stdout to the writer --strict replaced and returns that
// writer's error unchanged. A short write is io.ErrShortWrite. When nothing was
// held or written, it does not touch the writer, so a command that printed
// nothing cannot fail on a stdout it never used.
func (s *warningState) flush() error {
	if s == nil || s.buf == nil || s.real == nil || s.buf.Len() == 0 {
		return nil
	}
	n, err := s.real.Write(s.buf.Bytes())
	if err == nil && n < s.buf.Len() {
		return io.ErrShortWrite
	}
	return err
}

// WithWarnings returns env with warnings in caller order. A blank code or
// message is dropped. When ctx belongs to ax.Execute, the kept list is what
// --strict escalates. The last call in the run replaces that list.
func WithWarnings[T any](ctx context.Context, env Envelope[T], warnings ...Warning) Envelope[T] {
	env = contract.WithWarnings(env, warnings...)
	if state := warningStateFrom(ctx); state != nil {
		state.warnings = append([]Warning(nil), env.Warnings...)
	}
	return env
}
