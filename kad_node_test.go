package goed2k

import (
	"fmt"
	"net"
	"sync"
	"testing"

	"github.com/monkeyWie/goed2k/protocol"
	kadproto "github.com/monkeyWie/goed2k/protocol/kad"
)

func TestKadNodeConcurrentRunningTraversals(t *testing.T) {
	tracker := NewDHTTracker(0, 0)
	var wg sync.WaitGroup

	const workers = 8
	const iterations = 1000

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				target := kadproto.NewID(protocol.MustHashFromString(fmt.Sprintf("%032X", worker*iterations+j+1)))
				traversal := newKadTraversal(tracker.node, target, kadTraversalRefresh, 0, nil)
				if !tracker.node.addTraversal(traversal) {
					t.Errorf("addTraversal returned false for unique target")
					return
				}
				tracker.node.removeTraversal(traversal)
			}
		}(i)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < iterations; j++ {
			if got := tracker.Status().RunningTraversals; got < 0 {
				t.Errorf("unexpected negative running traversals: %d", got)
				return
			}
		}
	}()

	wg.Wait()
}

func TestKadTrackerTickAddNodeConcurrent(t *testing.T) {
	tracker := NewDHTTracker(0, 0)
	addr, err := net.ResolveUDPAddr("udp", "1.2.3.4:4672")
	if err != nil {
		t.Fatalf("resolve addr: %v", err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			tracker.AddNode(addr)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			tracker.node.tick()
		}
	}()
	wg.Wait()
}
