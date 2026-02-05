package traceability

import (
	"github.com/ipfs/go-cid"
	"github.com/libp2p/go-libp2p/core/peer"
)

type MessageQueueStat struct {
	PeerID         peer.ID
	BroadcastWants []cid.Cid
	PeerWants      []cid.Cid
	Cancels        []cid.Cid
}

type PeerStat struct {
	Sessions   []uint64
	WantHave   []cid.Cid
	WantBlocks []cid.Cid
	MsqStat    MessageQueueStat
}

type PeerManagerStat struct {
	Sessions       []uint64
	BroadcastWants []cid.Cid
	PeerStat       map[peer.ID]PeerStat
}
