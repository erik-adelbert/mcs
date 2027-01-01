// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// gomer-cmct solves a problem with a concurrent Monte-Carlo tree search.
package main

import (
	"time"

	"github.com/erik-adelbert/mcs/internal/command"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

func main() {
	command.SearchTree("CMCT", mcs.ConcurrentSearch, 20*time.Minute, new(mcs.Params))
}
