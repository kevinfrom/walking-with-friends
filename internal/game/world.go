package game

import (
	"math/rand/v2"
	"slices"
	"walking-with-friends/internal/shared/utils"
	"walking-with-friends/pb"
)

const (
	maxPos    = utils.GridSize - 1
	maxCoins  = 5
	coinEvery = 20 // steps between spawns: 2 seconds at 10 ticks/s
)

var spawns = [utils.MaxPlayers]point{
	{0, 0},
	{maxPos, 0},
	{0, maxPos},
	{maxPos, maxPos},
}

type point struct {
	x, y int32
}

type player struct {
	name  string
	x, y  int32
	dir   pb.Direction // pending move, cleared each step
	score int32
}

type Pickup struct {
	Slot  int
	Name  string
	Score int32 // the player's new total
}

type World struct {
	players [utils.MaxPlayers]*player // nil = free slot
	coins   []point
	steps   int
}

func (w *World) Join(name string) (int, bool) {
	for i := range w.players {
		if w.players[i] == nil {
			c := w.freeSpawn()
			w.players[i] = &player{name: name, x: c.x, y: c.y}
			return i, true
		}
	}
	return 0, false
}

func (w *World) Leave(slot int) {
	w.players[slot] = nil
}

// SetDir sets the player's next move. The last call before Step wins.
func (w *World) SetDir(slot int, dir pb.Direction) {
	if p := w.players[slot]; p != nil {
		p.dir = dir
	}
}

func (w *World) Step() []Pickup {
	var pickups []Pickup
	for i, p := range w.players {
		if p == nil {
			continue
		}
		x, y := target(p)
		if !w.occupied(x, y) {
			p.x, p.y = x, y
		}
		p.dir = pb.Direction_NONE

		if w.takeCoin(p.x, p.y) {
			p.score++
			pickups = append(pickups, Pickup{Slot: i, Name: p.name, Score: p.score})
		}
	}

	w.steps++
	if w.steps%coinEvery == 0 && len(w.coins) < maxCoins {
		w.spawnCoin()
	}
	return pickups
}

func (w *World) Snapshot() *pb.State {
	state := &pb.State{}
	for i, p := range w.players {
		if p != nil {
			state.Players = append(state.Players, &pb.Player{
				Id:    int32(i + 1),
				X:     p.x,
				Y:     p.y,
				Score: p.score,
				Name:  p.name,
			})
		}
	}
	for _, c := range w.coins {
		state.Coins = append(state.Coins, &pb.Coin{X: c.x, Y: c.y})
	}
	return state
}

func target(p *player) (int32, int32) {
	x, y := p.x, p.y
	switch p.dir {
	case pb.Direction_UP:
		y = max(y-1, 0)
	case pb.Direction_DOWN:
		y = min(y+1, maxPos)
	case pb.Direction_LEFT:
		x = max(x-1, 0)
	case pb.Direction_RIGHT:
		x = min(x+1, maxPos)
	}
	return x, y
}

func (w *World) occupied(x, y int32) bool {
	for _, p := range w.players {
		if p != nil && p.x == x && p.y == y {
			return true
		}
	}
	return false
}

func (w *World) freeSpawn() point {
	for _, c := range spawns {
		if !w.occupied(c.x, c.y) {
			return c
		}
	}
	panic("no free spawn")
}

func (w *World) takeCoin(x, y int32) bool {
	i := slices.Index(w.coins, point{x, y})
	if i < 0 {
		return false
	}
	w.coins = slices.Delete(w.coins, i, i+1)
	return true
}

// Only a few of the 256 cells are ever taken, so this finds one quickly
func (w *World) spawnCoin() {
	for {
		c := point{
			rand.Int32N(utils.GridSize),
			rand.Int32N(utils.GridSize),
		}
		if !w.occupied(c.x, c.y) && !slices.Contains(w.coins, c) {
			w.coins = append(w.coins, c)
			return
		}
	}
}
