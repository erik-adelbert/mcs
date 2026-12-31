// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Monte-Carlo trees for single player games.
// More information are available in [2008 Schadd et al.]
// see http://citeseerx.ist.psu.edu/viewdoc/download?doi=10.1.1.167.3355&rep=rep1&type=pdf

package mcs

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"sync/atomic"

	"mcs/pkg/chaingame"
)

// VisitThreshold is the minimal number of simulations a position has to go through
// before being registered in the tree as a node.
const VisitThreshold = 8

// MaxNodes is the size at which a search tree stops growing, which bounds the
// memory of long searches: a SameGame node weighs about 9 KB. It's read when a
// root is created. Concurrent walkers may overshoot it by a few nodes.
var MaxNodes = 500_000

// budget is shared by all the nodes of a tree.
type budget struct {
	nodes atomic.Int64
	max   int64
}

var nodeCounter struct {
	spinlock
	value int
}

func nodeCountInc() {
	nodeCounter.Lock()
	{
		nodeCounter.value++
	}
	nodeCounter.Unlock()
}

// NodeCount returns the grand total of created nodes.
func NodeCount() int {
	var count int
	nodeCounter.Lock()
	{
		count = nodeCounter.value
	}
	nodeCounter.Unlock()
	return count
}

func NodeCountReset() {
	nodeCounter.Lock()
	{
		nodeCounter.value = 0
	}
	nodeCounter.Unlock()
}

// NodeStatus reflects the cycle of nodes during Monte-Carlo Searches.
// A node is either up to date (Idle), or went through selection/expansion step (Walked),
// has been sent to simulation (Sampling) or out of simulation (Sampled). The status is
// eventually reset to Idle during the update step.
type NodeStatus int

const (
	idle NodeStatus = iota
	walked
	simulating
	simulated
	null
)

func (ns NodeStatus) String() string {
	switch ns {
	case idle:
		return "idle"
	case walked:
		return "walked"
	case simulated:
		return "simulated"
	case simulating:
		return "simulating"
	case null:
		return "nil"
	default:
		return "unknown"
	}
}

// Node composes a multi-branching tree asymptotically akin to mini-max tree.
type Node struct {
	spinlock // guards the fields below, don't copy a node

	edge   chaingame.Tile
	depth  int
	status NodeStatus

	up   *Node
	down []*Node

	hand  chaingame.ColorTiles // moves which haven't been expanded yet
	state chaingame.Game

	best Decision

	value float64

	mean     float64
	visits   float64
	variance float64

	ε float64
	c float64
	w float64

	tree *budget
}

// CloneRoot returns a memory independent copy of the calling node.
func CloneRoot(root *Node) *Node {
	initial, ε, c, w := root.State().Clone(), root.ε, root.c, root.w

	clone := NewRoot(initial, ε, c, w)
	clone.best = root.Best().Clone()

	return clone
}

// GrowTree expands a root node in order to bootstrap a search.
func GrowTree(root *Node) *Node {
	if root == nil || root.hand.Len(chaingame.AllColors) == 0 {
		// TODO: error  handling
		panic("no moves")
	}

	root.ExpandAll(math.Inf(1))

	return root
}

// NewNode allocates a Monte-Carlo tree node.
func NewNode(up *Node, edge chaingame.Tile, state chaingame.Game, hand chaingame.ColorTiles, ε, c, w float64) *Node {
	nodeCountInc()

	depth := 0
	if up != nil {
		depth = up.depth + 1
	}

	var node = Node{
		edge:   edge,
		up:     up,
		depth:  depth,
		status: idle,

		state: state,
		hand:  hand,

		ε: ε,
		c: c,
		w: w,
	}

	if up != nil {
		node.tree = up.tree
	} else {
		node.tree = &budget{max: int64(MaxNodes)}
	}
	node.tree.nodes.Add(1)

	return &node
}

// NewRoot initializes a node with an initial position and various constants used
// during the search.
func NewRoot(initial chaingame.Game, ε, c, w float64) *Node {
	return NewNode(nil, nil, initial, initial.Moves(), ε, c, w)
}

// Best returns the best sequence found so far.
func (n *Node) Best() Decision {
	n.Lock()
	defer n.Unlock()
	{
		return n.best
	}
}

// claim takes an idle node for simulation. It returns false when the node is
// already taken.
func (n *Node) claim() bool {
	n.Lock()
	defer n.Unlock()

	if n.status != idle {
		return false
	}
	n.status = walked

	return true
}

// Depth returns the distance from the calling node to the root node.
func (n *Node) Depth() int {
	n.Lock()
	defer n.Unlock()
	{
		return n.depth
	}
}

// Down returns a slice containing references to the children
// of the calling node.
func (n *Node) Down() []*Node {
	return n.down
}

// Downselect chooses next edge using linear ε-greedy algorithm:
// It chooses a random node with probability ε and uses UCB with probability 1-ε
// see https://arxiv.org/pdf/1402.6028.pdf
func (n *Node) Downselect() *Node {
	var node *Node

	n.Lock()
	{
		p := 1.0
		if n.visits > 0 {
			p = n.ε // ε-greedy

			// entropy logarithmic increase: p(0) = 0, p(1000)= 0.07, p(10000) = 0.21.
			// tests are disappointing but the idea isn't dead.
			// p = (1 - 1/math.Log(10+(n.visits/200))) / 2
		}

		greedy := rand.Float64() > p // selection by value, otherwise ε-greedy

		if node = n.pickIdle(greedy); node != nil {
			// Mark the node we descend through: until an update recomputes its value,
			// other walkers selecting by value rank it last and spread to other branches.
			n.value = math.Inf(-1)
			goto undersampling
		}
		// oversampling: every child is busy, pick one at random.
		// - feels like a prover stage could be plugged-in here.
		node = n.down[rand.Intn(len(n.down))]
		log.Printf("downselect: oversampling %p over %d\n", node, len(n.down))

	undersampling:
		// very core idea of Monte-Carlo tree: it's desirable to undersample, hopefully, with some sense.
	}
	n.Unlock()

	return node
}

// pickIdle returns an idle child of the calling node, the one of highest value
// when greedy and any of them otherwise. Ties are broken at random. It returns
// nil when every child is busy. The calling node must be locked.
func (n *Node) pickIdle(greedy bool) (picked *Node) {
	best, ties := math.Inf(-1), 0

	for _, child := range n.down {
		if !child.GetLock() {
			continue
		}
		status, value := child.status, child.value
		child.Unlock()

		if status != idle {
			continue
		}
		if !greedy {
			value = 0 // all the same
		}

		switch {
		case picked == nil || value > best:
			picked, best, ties = child, value, 1
		case value == best:
			if ties++; rand.Intn(ties) == 0 {
				picked = child
			}
		}
	}
	return
}

// Edge returns the move which leads to the calling node.
func (n *Node) Edge() chaingame.Tile {
	if n == nil {
		return nil
	}

	n.Lock()
	defer n.Unlock()
	{
		return n.edge
	}
}

// Evaluate set the UCB value of the calling node.
func (n *Node) Evaluate() float64 {
	value := n.UCB()
	n.Lock()
	{
		n.value = value
	}
	n.Unlock()

	return value
}

// ExpandOne creates and links a new children to the calling node.
func (n *Node) ExpandOne(move chaingame.Tile) *Node {
	state := n.State().Clone().Remove(move)
	moves := state.Moves()

	node := NewNode(n, move, state, moves, n.ε, n.c, n.w)

	n.Lock()
	{
		n.down = append(n.down, node)
	}
	n.Unlock()

	return node
}

// ExpandAll creates and links children for every legal move from
// the position of the calling node.
func (n *Node) ExpandAll(value float64) {
	for _, move := range n.Hand().Tiles(chaingame.AllColors) {
		node := n.ExpandOne(move)
		node.SetValue(value)
	}

	n.Lock()
	{
		n.hand = nil
	}
	n.Unlock()
}

// grow expands one of the untried moves of a node which has been visited often
// enough. It returns nil when there is nothing to expand, as in a finished game,
// or when the tree is full.
func (n *Node) grow() *Node {
	if n.full() || n.IsTerminal() || n.Visits() <= VisitThreshold {
		return nil
	}

	// The hand may be empty: the game is over, or another walker drew the last move.
	move := n.RandomNewEdge()
	if len(move) == 0 {
		return nil
	}

	return n.ExpandOne(move)
}

// descend walks down the tree from the calling node, expanding a child on the
// way out if it's time to. It returns the node it reaches, with the moves which
// lead there and their score.
func (n *Node) descend() (*Node, Decision) {
	var path Decision

	step := func(child *Node) {
		n = child

		move := n.Edge()
		path.moves = append(path.moves, move)
		path.score += n.state.Rules.Move(len(move))
	}

	for n.canDescend() {
		step(n.Downselect())
	}
	if child := n.grow(); child != nil {
		step(child)
	}

	return n, path
}

// full tells whether the tree of the calling node has reached its size limit.
func (n *Node) full() bool {
	return n.tree.nodes.Load() >= n.tree.max
}

// canDescend tells whether selection goes on below the calling node: all its
// moves have been expanded, or some have and the tree can't grow anymore.
func (n *Node) canDescend() bool {
	if n.IsExpanded() {
		return true
	}

	if !n.full() {
		return false
	}

	n.Lock()
	defer n.Unlock()

	return len(n.down) > 0
}

// Hand lists all the legal moves for the calling node.
func (n *Node) Hand() chaingame.ColorTiles {
	n.Lock()
	defer n.Unlock()
	{
		return n.hand
	}
}

// IsExpanded states if whether or not all the legal moves
// of the calling node have been expanded in the tree.
func (n *Node) IsExpanded() bool {
	if n == nil {
		return false
	}

	n.Lock()
	defer n.Unlock()
	{
		return n.hand.Len(chaingame.AllColors) == 0 && len(n.down) > 0
	}
}

// IsFringe states if whether or not the calling node is a leaf.
func (n *Node) IsFringe() bool {
	if n == nil {
		return false
	}

	n.Lock()
	defer n.Unlock()
	{
		return len(n.down) == 0 && n.hand.Len(chaingame.AllColors) > 0
	}
}

// IsTerminal is true if the calling node is the second to
// last move of a game.
func (n *Node) IsTerminal() bool {
	if n == nil {
		return false
	}

	n.Lock()
	defer n.Unlock()
	{
		return len(n.down) == 0 && n.hand.Len(chaingame.AllColors) == 1
	}
}

// Mean is the running mean score of the calling node.
func (n *Node) Mean() float64 {
	n.Lock()
	defer n.Unlock()
	{
		return n.mean
	}
}

// RandomNewEdge removes and return a move from the calling node's hand.
func (n *Node) RandomNewEdge() (move chaingame.Tile) {
	n.Lock()
	{
		move = n.hand.PickTile(chaingame.NoColor)
	}
	n.Unlock()

	return
}

// SampleVariance is guaranteed to be numerically stable.
func (n *Node) SampleVariance() float64 {
	n.Lock()
	defer n.Unlock()
	{
		return n.variance / (n.visits - 1)
	}
}

// SetStatus is a safe setter.
func (n *Node) SetStatus(status NodeStatus) {
	n.Lock()
	{
		n.status = status
	}
	n.Unlock()
}

// SetValue is a safe setter.
func (n *Node) SetValue(value float64) {
	n.Lock()
	{
		n.value = value
	}
	n.Unlock()
}

// State returns the position associated to the calling node.
func (n *Node) State() chaingame.Game {
	return n.state
}

// Status is a safe getter.
func (n *Node) Status() NodeStatus {
	if n == nil {
		return null
	}

	n.Lock()
	defer n.Unlock()
	{
		return n.status
	}
}

// StDev is a safe running standard deviation.
func (n *Node) StDev() float64 {
	return math.Sqrt(n.Variance())
}

func (n *Node) String() string {
	if n == nil {
		return "nil node"
	}

	var sb strings.Builder
	n.Lock()
	{
		if n.edge != nil {
			sb.WriteString("edge: ")
			sb.WriteString(n.edge.String())
			sb.WriteByte('\n')
		} else {
			sb.WriteString("edge: nil\n")
		}

		if _, err := fmt.Fprintf(&sb, "depth: %d\n", n.depth); err != nil {
			panic(err)
		}

		sb.WriteString("status: ")
		sb.WriteString(n.status.String())
		sb.WriteByte('\n')

		sb.WriteByte('\n')

		if _, err := fmt.Fprintf(&sb, "up: %p\n", n.up); err != nil {
			panic(err)
		}

		if _, err := fmt.Fprintf(&sb, "down: (%d)\n", len(n.down)); err != nil {
			panic(err)
		}

		for i := 0; i < len(n.down); i++ {
			if _, err := fmt.Fprintf(&sb, "%2d: %v\t@%p\t", i, n.down[i].edge, n.down[i]); err != nil {
				panic(err)
			}

			if (i+1)%3 == 0 {
				sb.WriteByte('\n')
			}
		}

		sb.WriteByte('\n')

		if _, err := fmt.Fprint(&sb, "\nhand: ", n.hand, "\n"); err != nil {
			panic(err)
		}

		sb.WriteByte('\n')
		sb.WriteString("state:")
		sb.WriteByte('\n')
		sb.WriteString(n.state.String())
		sb.WriteByte('\n')

		sb.WriteByte('\n')
		sb.WriteString("best:")
		sb.WriteByte('\n')
		sb.WriteString(n.best.String())
		sb.WriteByte('\n')

		if _, err := fmt.Fprintf(&sb, "value = %g\n", n.value); err != nil {
			panic(err)
		}

		if _, err := fmt.Fprintf(&sb, "mean = %g, visits = %g, variance = %g\n", n.mean, n.visits, n.variance); err != nil {
			panic(err)
		}

		if _, err := fmt.Fprintf(&sb, "ε = %g, c = %g, w = %g", n.ε, n.c, n.w); err != nil {
			panic(err)
		}
	}
	n.Unlock()
	return sb.String()
}

// UCB calls the package wide enabled UCB formula.
func (n *Node) UCB() float64 {
	return SelectedUCB(n)
}

// Up enables tree navigation toward tree's root.
func (n *Node) Up() *Node {
	return n.up
}

// UpdateTree guides the search: it back propagates outcomes from simulations
// in the tree path leading to the calling node. It records the best sequence
// running through this node that has been found so far. It maintains running
// mean and variance with a numerically stable technique. Finally it computes
// UCB values enabling next search iteration to select the most promising node.
func (n *Node) UpdateTree(decision Decision) {
	if n != nil {
		n.Lock()
		{
			n.visits++

			score := decision.score

			// Running mean and variance from B. P. Welford.
			// This variance computation is numerically stable.
			// see:
			// D.E. Knuth TAOCP Vol 2, page 232, 3rd edition.
			old := n.mean
			cur := old + (score-old)/n.visits

			n.variance = n.variance + (score-old)*(score-cur)
			n.mean = cur

			// Scores can be negative: the first decision is recorded whatever it is.
			if len(n.best.moves) == 0 || score > n.best.Score() {
				n.best = decision
			}
		}
		n.Unlock()

		n.up.UpdateTree(decision)

		n.Evaluate()
	}
}

// value returns the calling node's search score.
func (n *Node) Value() float64 {
	n.Lock()
	defer n.Unlock()
	{
		return n.value
	}
}

// Variance maintains a running variance for the calling node.
func (n *Node) Variance() float64 {
	n.Lock()
	defer n.Unlock()
	{
		return n.variance / n.visits
	}
}

// Visits returns the number of simulations that run through the calling node.
func (n *Node) Visits() float64 {
	if n == nil {
		return 1.0
	}

	n.Lock()
	defer n.Unlock()
	{
		return n.visits
	}
}
