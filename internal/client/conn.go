package client

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"
	"time"
	"walking-with-friends/internal/shared/utils"
	"walking-with-friends/pb"

	"github.com/segmentio/encoding/proto"
)

type Conn struct {
	udp    net.Conn
	logger *slog.Logger
	name   string
	seq    uint32
	joined atomic.Bool
	state  atomic.Pointer[pb.State]
	errs   chan error
}

func Dial(cfg Config, logger *slog.Logger) (*Conn, error) {
	udp, err := net.Dial("udp", cfg.ServerAddr())
	if err != nil {
		return nil, err
	}
	logger.Debug("joining", "addr", cfg.ServerAddr())
	c := &Conn{
		udp:    udp,
		logger: logger,
		name:   cfg.Name(),
		errs:   make(chan error, 1),
	}
	go func() { c.errs <- c.readLoop() }()
	go c.keepAlive()
	return c, nil
}

// State returns the latest state, or nil before the first one arrives.
func (c *Conn) State() *pb.State {
	return c.state.Load()
}

// Errs receives the error that ended the connection.
func (c *Conn) Errs() <-chan error {
	return c.errs
}

func (c *Conn) Move(dir pb.Direction) {
	c.seq++
	c.logger.Debug("move", "dir", dir, "seq", c.seq)
	c.send(&pb.ClientMessage{
		Msg: &pb.ClientMessage_Input{
			Input: &pb.Input{Dir: dir, Seq: c.seq},
		},
	})
}

func (c *Conn) Close() error {
	c.send(&pb.ClientMessage{Msg: &pb.ClientMessage_Leave{Leave: &pb.Leave{}}})
	return c.udp.Close()
}

func (c *Conn) send(msg *pb.ClientMessage) error {
	b, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = c.udp.Write(b)
	return err
}

// keepAlive retries Join until welcomed, then pings.
func (c *Conn) keepAlive() {
	for {
		msg := &pb.ClientMessage{Msg: &pb.ClientMessage_Join{Join: &pb.Join{Name: c.name}}}
		wait := 250 * time.Millisecond
		if c.joined.Load() {
			msg = &pb.ClientMessage{Msg: &pb.ClientMessage_Ping{Ping: &pb.Ping{}}}
			wait = time.Second
		}
		if errors.Is(c.send(msg), net.ErrClosed) {
			return
		}
		time.Sleep(wait)
	}
}

func (c *Conn) readLoop() error {
	buf := make([]byte, utils.MaxPacket)
	for {
		c.udp.SetReadDeadline(time.Now().Add(utils.Timeout))
		n, err := c.udp.Read(buf)
		if err != nil {
			return fmt.Errorf("no response from server: %w", err)
		}
		var msg pb.ServerMessage
		if proto.Unmarshal(buf[:n], &msg) != nil {
			continue
		}
		switch m := msg.Msg.(type) {
		case *pb.ServerMessage_Welcome:
			if c.joined.CompareAndSwap(false, true) {
				c.logger.Info("joined", "player", m.Welcome.GetYourId())
			}
		case *pb.ServerMessage_State:
			if m.State.GetTick() > c.state.Load().GetTick() {
				c.state.Store(m.State)
			}
		case *pb.ServerMessage_Error:
			return errors.New(m.Error.GetText())
		}
	}
}
