// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcs

import (
	"context"
	"reflect"
	"runtime"
)

// Search is a function that implements a Monte-Carlo technique. It explores a
// tree until the context is done and returns the best game found.
type Search func(context.Context, *Tree) (Decision, error)

func (s Search) String() string {
	return runtime.FuncForPC(reflect.ValueOf(s).Pointer()).Name()
}
