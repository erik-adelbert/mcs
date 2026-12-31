// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

import (
	"fmt"
	"strings"
)

// An Histogram counts blocks by color.
type Histogram [AllColors]int

func (h Histogram) String() string {
	var sb strings.Builder
	for c, n := range h {
		if n > 0 {
			fmt.Fprintf(&sb, " %v:%d", Color(c), n)
		}
	}
	return "[" + strings.TrimPrefix(sb.String(), " ") + "]"
}
