package bench

import (
	"fmt"
	"sync/atomic"
	"testing"

	"golang.org/x/sync/errgroup"
)

func TestAtomicOnce(t *testing.T) {
	d := DataInfo{}
	d.do()
	group := errgroup.Group{}
	for range 3 {
		group.Go(
			func() error {
				d.do()
				return nil
			})
	}
	group.Wait()
}

type DataInfo struct {
	running atomic.Bool
	pending atomic.Int64
}

func (c *DataInfo) do() {
	c.pending.Add(1)
	fmt.Println("pedding +")
	if !c.running.CompareAndSwap(false, true) {
		return
	}
	// defer c.running.Store(false)
	count := c.pending.Load()
	fmt.Printf("pedding: %d\n", count)
	for {
		if count == 0 {
			if c.running.CompareAndSwap(true, false) {
				count = c.pending.Load()
				if count == 0 {
					break
				}
			} else {
				break
			}
		}
		fmt.Println("handle ....")
		// do .....
		// e := c.handle()
		// if e != nil {
		// 	dot.Logger.Error().Msg(e.String())
		// }

		count = c.pending.Add(-count)
	}
}
