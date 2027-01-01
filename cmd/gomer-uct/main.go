// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// gomer-uct solves a problem with a classical UCT.
package main

import (
	"time"

	"mcs/internal/command"
	"mcs/pkg/mcs"
)

func main() {
	command.SearchTree("UCT", mcs.ConfidentSearch, time.Minute, new(mcs.Params))
}
