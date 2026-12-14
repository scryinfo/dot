package bench

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sync/errgroup"
)

func TestAtomicOnce(t *testing.T) {
	d := DataInfo{}
	d.Do()
	group := errgroup.Group{}
	for range 10000 {
		group.Go(
			func() error {
				d.Do()
				return nil
			})
	}
	group.Wait()
	d.testGroup.Wait()
	if d.testPeddingTs.Load() > d.testHandleTs.Load() {
		t.Errorf(" d.testPeddingTs.Load() >= d.testHandleTs.Load(), %d - %d = %d\n", d.testPeddingTs.Load(), d.testHandleTs.Load(), d.testPeddingTs.Load()-d.testHandleTs.Load())
	} else {
		fmt.Println("test is ok")
	}
}

// 在正式的代码中，所以以test开头的字段都不需要，它们只是拿来测试的，业务中并不需要它们
type DataInfo struct {
	running       atomic.Bool
	pending       atomic.Bool
	testCount     atomic.Int64
	testPeddingTs atomic.Int64
	testHandleTs  atomic.Int64
	testGroup     errgroup.Group
}

// 使用原子变量合并调用请求handle
// 注1 do不阻塞的并发调用
// 注2 多次的do会合并成一个handle
// 注3 在handle过程中产生的请求，不会丢
func (c *DataInfo) Do() {
	c.pending.Store(true) // c.pending.CompareAndSwap(false, true), 不确定那个性能更好，如果需要可以测试后再作选择
	ts := time.Now().UnixNano()
	c.testPeddingTs.Store(ts)
	fmt.Println("pedding +: ", ts)
	if c.running.CompareAndSwap(false, true) { //拿运行权
		c.testGroup.Go(func() error { //使用testGroup是为了等待 c.run运行完成， 正式代码中有需要等c.run运行完成的需求，就加上，否则不需要使用group来运行c.run()
			c.run()
			return nil
		})
	}
}

func (c *DataInfo) run() {
	for {
		if c.pending.Swap(false) {
			c.handle()
			ts := time.Now().UnixNano()
			c.testHandleTs.Store(ts)
			fmt.Println("handled: ", ts)
			continue
		}
		c.running.Store(false)
		if !c.pending.Load() {
			return
		}
		if !c.running.CompareAndSwap(false, true) { //重新拿运行权，如果拿到就运行，没有拿到说明有其它在运行，直接返回
			return
		}
	}
}

// 这个函数不能有panic
func (c *DataInfo) handle() {
	count := c.testCount.Add(1)
	time.Sleep(time.Microsecond * 3)
	fmt.Printf("%t once call\n", count == 1)
	c.testCount.Add(-1)
}
