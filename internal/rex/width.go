package rex

import (
	"errors"
	"math"
	"time"
)

// layoutNode is the layout of a Rex window, as session.view gives it.
type layoutNode struct {
	Rect    [4]float64 `json:"rect"`
	BlockID string     `json:"block_id"`
	Split   *struct {
		SplitID   string      `json:"split_id"`
		Direction string      `json:"direction"`
		Ratio     float64     `json:"ratio"`
		Before    *layoutNode `json:"before"`
		After     *layoutNode `json:"after"`
	} `json:"split"`
}

// find returns the node of a block.
func (n *layoutNode) find(block string) *layoutNode {
	if n == nil {
		return nil
	}
	if n.BlockID == block {
		return n
	}
	if n.Split == nil {
		return nil
	}
	if f := n.Split.Before.find(block); f != nil {
		return f
	}
	return n.Split.After.find(block)
}

// edge returns the first block of a node, or its last block.
func (n *layoutNode) edge(last bool) string {
	for n.Split != nil {
		if last {
			n = n.Split.After
		} else {
			n = n.Split.Before
		}
	}
	return n.BlockID
}

// parent returns the split that holds block directly, if there is one.
func (n *layoutNode) parent(block string) *layoutNode {
	if n == nil || n.Split == nil {
		return nil
	}
	if n.Split.Before.BlockID == block || n.Split.After.BlockID == block {
		return n
	}
	if p := n.Split.Before.parent(block); p != nil {
		return p
	}
	return n.Split.After.parent(block)
}

// tiled returns the tiled layout of the window that holds block.
func tiled(block string) (Place, *layoutNode, error) {
	place, err := Locate(block)
	if err != nil {
		return place, nil, err
	}
	var view struct {
		Windows []struct {
			WindowID string `json:"window_id"`
			Layers   []struct {
				Kind   string      `json:"kind"`
				Layout *layoutNode `json:"layout"`
			} `json:"layers"`
		} `json:"windows"`
	}
	if err := Call(place.Session, "session.view", map[string]any{"session_id": place.Session}, &view); err != nil {
		return place, nil, err
	}
	for _, w := range view.Windows {
		if w.WindowID != place.Window {
			continue
		}
		for _, l := range w.Layers {
			if l.Kind == "tiled" {
				return place, l.Layout, nil
			}
		}
	}
	return place, nil, errors.New("the pane's window has no tiled layout")
}

// HoldWidth keeps a pane cols wide while a new layout settles. With
// Autobalance Splits on, the Rex app shares the width evenly after a pane
// opens, and this sets it back.
func HoldWidth(self string, cols int) {
	if self == "" || cols <= 0 {
		return
	}
	for range 15 {
		setWidth(self, cols)
		time.Sleep(100 * time.Millisecond)
	}
}

func setWidth(self string, cols int) {
	place, layout, err := tiled(self)
	if err != nil {
		return
	}
	p, node := layout.parent(self), layout.find(self)
	if p == nil || node == nil || p.Split.Direction != "horizontal" || p.Rect[2] <= 0 || node.Rect[2] <= 0 {
		return
	}
	var size struct {
		Columns int     `json:"columns"`
		Owner   *string `json:"owner"`
	}
	// Without an owner, no window shows the pane and its size is not real.
	if Call(place.Session, Terminal+".size", map[string]any{"block_id": self}, &size) != nil || size.Columns == 0 || size.Owner == nil {
		return
	}
	window := float64(size.Columns) / node.Rect[2]
	share := min(0.5, float64(cols)/(window*p.Rect[2]))
	before, after, ratio := self, p.Split.After.edge(false), share
	if p.Split.After.BlockID == self {
		before, after, ratio = p.Split.Before.edge(true), self, 1-share
	}
	if math.Abs(p.Split.Ratio-ratio) < 0.01 {
		return
	}
	Call(place.Session, "session.resize_pane", map[string]any{
		"session_id":      place.Session,
		"direction":       "horizontal",
		"before_block_id": before,
		"after_block_id":  after,
		"ratio":           ratio,
	}, nil)
}
