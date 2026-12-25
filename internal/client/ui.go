package client

import (
	"image/color"
	"strconv"
	"walking-with-friends/internal/shared/utils"
	"walking-with-friends/pb"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	cell       = 32 // pixels
	windowSize = utils.GridSize * cell
)

var keys = map[ebiten.Key]pb.Direction{
	ebiten.KeyArrowUp:    pb.Direction_UP,
	ebiten.KeyArrowDown:  pb.Direction_DOWN,
	ebiten.KeyArrowLeft:  pb.Direction_LEFT,
	ebiten.KeyArrowRight: pb.Direction_RIGHT,
}

var colors = [utils.MaxPlayers]color.RGBA{
	{230, 80, 80, 255},
	{80, 160, 230, 255},
	{90, 200, 120, 255},
	{240, 200, 80, 255},
}

type ui struct {
	conn *Conn
}

// RunUI blocks until the window closes or the connection fails.
func RunUI(conn *Conn) error {
	ebiten.SetWindowSize(windowSize, windowSize)
	ebiten.SetWindowTitle("Walking With Friends")
	return ebiten.RunGame(&ui{conn: conn})
}

// Update runs 60 times per second
func (u *ui) Update() error {
	select {
	case err := <-u.conn.Errs():
		return err
	default:
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}
	for key, dir := range keys {
		// Send on press, then every 100ms while held
		if inpututil.KeyPressDuration(key)%6 == 1 {
			u.conn.Move(dir)
		}
	}
	return nil
}

func (u *ui) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{30, 30, 40, 255})
	state := u.conn.State()

	for _, c := range state.GetCoins() {
		vector.FillCircle(screen,
			float32(c.GetX()*cell+cell/2), float32(c.GetY()*cell+cell/2),
			cell/4, color.RGBA{255, 215, 0, 255}, true)
	}
	for _, p := range state.GetPlayers() {
		x, y := int(p.GetX())*cell, int(p.GetY())*cell
		vector.FillRect(screen, float32(x), float32(y), cell, cell, colors[p.GetId()-1], false)
		ebitenutil.DebugPrintAt(screen, strconv.Itoa(int(p.GetScore())), x+4, y+4)

		// Name above the square, or below it on the top row
		nameY := y - 16
		if nameY < 0 {
			nameY = y + cell
		}
		ebitenutil.DebugPrintAt(screen, p.GetName(), x, nameY)
	}
}

func (u *ui) Layout(_, _ int) (int, int) {
	return windowSize, windowSize
}
