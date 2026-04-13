package ingest

import (
	"context"
	"net"
	"time"

	"sonaka/event-tracker/server/internal/store"
)

const maxUDPPacket = 65536

// Server serves UDP ingest until ctx is cancelled.
type Server struct {
	Conn *net.UDPConn
	Store       *store.EventStore
	MaxPayload  int
	ReadTimeout time.Duration
}

// ListenUDP opens a UDP listener for addr (e.g. ":9000").
func ListenUDP(addr string) (*net.UDPConn, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}
	return net.ListenUDP("udp", udpAddr)
}

// Run reads datagrams and dispatches to Handle until ctx is done.
func (s *Server) Run(ctx context.Context) error {
	buf := make([]byte, maxUDPPacket)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if s.ReadTimeout > 0 {
			_ = s.Conn.SetReadDeadline(time.Now().Add(s.ReadTimeout))
		}
		n, raddr, err := s.Conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		received := time.Now().UTC()
		payload := make([]byte, n)
		copy(payload, buf[:n])
		remote := raddr.String()
		_ = Handle(ctx, s.Store, remote, payload, s.MaxPayload, received)
	}
}
