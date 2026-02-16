package engine

import "sync/atomic"

type Context struct {
	WorkflowID string
	Store      StepStore
	seq        uint64
}

func NewContext(workflowID string, store StepStore) *Context {
	return &Context{
		WorkflowID: workflowID,
		Store:      store,
		seq:        0,
	}
}

func (c *Context) NextSequence() uint64 {
	return atomic.AddUint64(&c.seq, 1) - 1
}
