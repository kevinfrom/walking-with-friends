package server

import (
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"sync"
	"time"
	"walking-with-friends/internal/game"
	"walking-with-friends/internal/shared/utils"
	"walking-with-friends/pb"

	"github.com/google/uuid"
	"github.com/segmentio/encoding/proto"
)

const tickRate = 100 * time.Millisecond

type Scores interface {
	Add(playerID uuid.UUID, name string, points int64)
}

type session struct {
	addr     netip.AddrPort
	playerID uuid.UUID
	lastSeen time.Time
	lastSeq  uint32
}

type Server struct {
	conn     *net.UDPConn
	logger   *slog.Logger
	scores   Scores
	mu       sync.Mutex
	tickNo   uint32
	world    game.World
	sessions [utils.MaxPlayers]*session // same slots as world
}

func Listen(cfg Config, logger *slog.Logger, scores Scores) (*Server, error) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: cfg.Port()})
	if err != nil {
		return nil, err
	}
	logger.Info("listening", "addr", conn.LocalAddr())
	return &Server{
		conn:   conn,
		logger: logger,
		scores: scores,
	}, nil
}

// Close stops Run.
func (s *Server) Close() error {
	return s.conn.Close()
}

// Run blocks until Close is called.
func (s *Server) Run() error {
	go func() {
		for range time.Tick(tickRate) {
			s.tick()
		}
	}()

	buf := make([]byte, utils.MaxPacket)
	for {
		n, addr, err := s.conn.ReadFromUDPAddrPort(buf)
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			continue // one client's error shouldn't stop the server
		}
		var msg pb.ClientMessage
		if proto.Unmarshal(buf[:n], &msg) == nil {
			s.handle(addr, &msg)
		}
	}
}

func (s *Server) handle(addr netip.AddrPort, msg *pb.ClientMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()

	slot, ok := s.find(addr)
	if !ok {
		join := msg.GetJoin()
		if join == nil {
			s.logger.Debug("ignored unknown sender", "addr", addr)
			return
		}
		name := cleanName(join.GetName())
		if slot, ok = s.world.Join(name); !ok {
			s.logger.Debug("rejected join, game is full", "addr", addr, "name", name)
			s.sendError(addr, "game is full")
			return
		}
		id := uuid.New()
		s.sessions[slot] = &session{addr: addr, playerID: id}
		s.logger.Info("player joined", "player", slot+1, "id", id, "name", name, "addr", addr)
	}
	sess := s.sessions[slot]
	sess.lastSeen = time.Now() // any message counts, including Ping

	switch m := msg.Msg.(type) {
	case *pb.ClientMessage_Join:
		// Also answers repeated joins, in case the first Welcome was lost
		s.send(addr, &pb.ServerMessage{Msg: &pb.ServerMessage_Welcome{
			Welcome: &pb.Welcome{YourId: int32(slot + 1)}}})
	case *pb.ClientMessage_Input:
		if m.Input.GetSeq() > sess.lastSeq {
			sess.lastSeq = m.Input.GetSeq()
			s.world.SetDir(slot, m.Input.GetDir())
			s.logger.Debug("input", "player", slot+1,
				"dir", m.Input.GetDir(), "seq", m.Input.GetSeq())
		}
	case *pb.ClientMessage_Leave:
		s.remove(slot, "left")
	}
}

func (s *Server) tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tickNo++

	for i, sess := range s.sessions {
		if sess != nil && time.Since(sess.lastSeen) > utils.Timeout {
			s.remove(i, "timeout")
		}
	}

	for _, p := range s.world.Step() {
		s.scores.Add(s.sessions[p.Slot].playerID, p.Name, 1)
		s.logger.Debug("coin picked up", "player", p.Slot+1, "name", p.Name, "score", p.Score)
	}

	state := s.world.Snapshot()
	state.Tick = s.tickNo
	msg := &pb.ServerMessage{Msg: &pb.ServerMessage_State{State: state}}
	for _, sess := range s.sessions {
		if sess != nil {
			s.send(sess.addr, msg)
		}
	}
}

func (s *Server) find(addr netip.AddrPort) (int, bool) {
	for i, sess := range s.sessions {
		if sess != nil && sess.addr == addr {
			return i, true
		}
	}
	return 0, false
}

func (s *Server) remove(slot int, reason string) {
	s.sessions[slot] = nil
	s.world.Leave(slot)
	s.logger.Info("player removed", "player", slot+1, "reason", reason)
}

func (s *Server) sendError(addr netip.AddrPort, text string) {
	s.send(addr, &pb.ServerMessage{
		Msg: &pb.ServerMessage_Error{
			Error: &pb.Error{Text: text},
		},
	})
}

func (s *Server) send(addr netip.AddrPort, msg *pb.ServerMessage) {
	b, err := proto.Marshal(msg)
	if err != nil {
		s.logger.Error("marshal failed", "err", err)
		return
	}
	if _, err := s.conn.WriteToUDPAddrPort(b, addr); err != nil {
		s.logger.Debug("send failed", "addr", addr, "err", err)
	}
}
