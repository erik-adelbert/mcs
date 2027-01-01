// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package nrpa

import "math"

// A policy maps the codes of moves to their weights, 0 by default. It's an
// open addressing hash table: NRPA copies policies all the time, and a copy
// between two tables of this kind is a plain copy of memory which allocates
// nothing once they have grown. The zero value is an empty policy.
//
// Codes are expected to be well distributed and can't be 0, which marks the
// empty slots.
type policy struct {
	codes   []uint64
	weights []float64
	used    int
}

const minPolicySize = 1 << 10 // a power of two

// slot returns the index of a code, or the index of the empty slot where it
// would go. The table mustn't be empty.
func (p *policy) slot(code uint64) int {
	mask := uint64(len(p.codes) - 1)

	i := code & mask
	for p.codes[i] != code && p.codes[i] != 0 {
		i = (i + 1) & mask
	}
	return int(i)
}

// weight returns the weight of a code.
func (p *policy) weight(code uint64) float64 {
	if len(p.codes) == 0 {
		return 0
	}
	return p.weights[p.slot(code)]
}

// add changes the weight of a code.
func (p *policy) add(code uint64, delta float64) {
	if 2*(p.used+1) > len(p.codes) { // at most half full
		p.grow()
	}

	i := p.slot(code)
	if p.codes[i] == 0 {
		p.codes[i] = code
		p.used++
	}
	p.weights[i] += delta
}

func (p *policy) grow() {
	codes, weights := p.codes, p.weights

	size := max(minPolicySize, 2*len(codes))
	p.codes, p.weights = make([]uint64, size), make([]float64, size)

	for i, code := range codes {
		if code != 0 {
			j := p.slot(code)
			p.codes[j], p.weights[j] = code, weights[i]
		}
	}
}

// clear forgets all the weights and keeps the storage.
func (p *policy) clear() {
	clear(p.codes)
	clear(p.weights)
	p.used = 0
}

// copyFrom makes p an independent copy of src, reusing its storage.
func (p *policy) copyFrom(src *policy) {
	p.codes = append(p.codes[:0], src.codes...)
	p.weights = append(p.weights[:0], src.weights...)
	p.used = src.used
}

// adapt raises the weights of the moves of a game and lowers the weights of
// their alternatives in proportion to their probabilities, which take the
// biases of the moves into account. Deltas is a buffer, it's returned for the
// next call.
func (p *policy) adapt(r *rollout, alpha float64, deltas []float64) []float64 {
	deltas = deltas[:0]

	// All the changes are computed from the current weights before any is applied.
	for ply, chosen := range r.chosen {
		first := len(deltas)

		sum := 0.0
		for i := r.starts[ply]; i < r.starts[ply+1]; i++ {
			e := math.Exp(p.weight(r.codes[i]) + r.biases[i])
			deltas = append(deltas, e)
			sum += e
		}

		for i := first; i < len(deltas); i++ {
			deltas[i] *= -alpha / sum
		}
		deltas[first+chosen] += alpha
	}

	for i, code := range r.codes {
		p.add(code, deltas[i])
	}

	return deltas
}
