package sandbox

import (
	"context"
	"io"
)

// InterruptRestore is a demo fault. Keep stdin open after a partial header,
// then cancel the real restore only after observing pg_restore in the PID
// namespace. A failed observation is a drill error, not an interruption.
func (s *Instance) InterruptRestore(ctx context.Context, in io.Reader) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	r, w := io.Pipe()
	defer r.Close()
	stop := context.AfterFunc(ctx, func() { w.CloseWithError(ctx.Err()) })
	defer stop()
	done := make(chan error, 1)
	go func() { done <- s.Restore(ctx, r); r.Close() }()
	_, err := io.CopyN(w, in, 12)
	if err == nil {
		err = s.run(ctx, nil, nil, "sh", "-ec", `until grep -qsx pg_restore /proc/[0-9]*/comm; do sleep 0.05; done`)
	}
	cancel()
	restoreErr := <-done
	if err != nil {
		return err
	}
	return restoreErr
}
