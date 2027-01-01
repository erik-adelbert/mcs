// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// gomer-meta solves a problem with several concurrent searches, one after the other.
package main

import (
	"flag"
	"time"

	"github.com/erik-adelbert/mcs/internal/command"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

func main() {
	var params mcs.Params
	flag.IntVar(&params.Restarts, "restarts", 0, "number of searches, 0 to choose from the timeout")

	command.SearchTree("Meta", mcs.MetaSearch, time.Minute, &params)
}
