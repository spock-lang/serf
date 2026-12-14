package serf

import (
	"io"
	"log"
	"net"
	"testing"
	"time"
)

func TestHandlePruneDoesNotEraseRejoinedAliveMember(t *testing.T) {
	eventCh := make(chan Event, 16)
	conf := DefaultConfig()
	conf.NodeName = "node-a"
	conf.DisableCoordinates = true
	conf.BroadcastTimeout = 30 * time.Millisecond
	conf.LeavePropagateDelay = 10 * time.Millisecond
	conf.EventCh = eventCh

	s := &Serf{
		config:        conf,
		logger:        log.New(io.Discard, "", 0),
		members:       make(map[string]*memberState),
		recentIntents: make(map[string]nodeIntent),
	}
	s.clock.Increment()

	target := &memberState{
		Member: Member{
			Name:   "node-b",
			Addr:   net.IPv4(127, 0, 0, 2),
			Port:   7946,
			Status: StatusAlive,
		},
		statusLTime: 1,
	}
	s.members["node-b"] = target

	if !s.handleNodeLeaveIntent(&messageLeave{LTime: 5, Node: "node-b", Prune: true}) {
		t.Fatal("expected leave intent to be accepted")
	}
	if !s.handleNodeJoinIntent(&messageJoin{LTime: 6, Node: "node-b"}) {
		t.Fatal("expected join intent at LTime=6 to be accepted")
	}

	time.Sleep(100 * time.Millisecond)

	s.memberLock.RLock()
	m, ok := s.members["node-b"]
	s.memberLock.RUnlock()
	if !ok {
		t.Fatal("handlePrune erased node-b even though it rejoined and became StatusAlive with a newer LTime")
	}
	if m.Status != StatusAlive {
		t.Fatalf("node-b status = %v, want StatusAlive", m.Status)
	}
}
