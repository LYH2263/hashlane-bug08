package hashlane

import (
	"context"
	"fmt"
)

var describeSizeHint int

func (e *Engine) PutString(ctx context.Context, id, s string) error {
	if err := e.Put(ctx, id, []byte(s), nil); err != nil {
		return err
	}
	e.mu.Lock()
	describeSizeHint = len(e.items)
	e.mu.Unlock()
	return nil
}

func (e *Engine) Describe() string {
	st := e.Stats()
	return fmt.Sprintf("ok=%d fail=%d size=%d", st.OK, st.Fail, describeSizeHint)
}
