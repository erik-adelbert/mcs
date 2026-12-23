# mcs
mcs is a Golang package implementing CMCT, a Concurrent Monte-Carlo Search for Trees akin to a concurrent UCT.

```bash
$ git clone https://github.com/erik-adelbert/mcs.git
$ cd mcs
$ go run ./cmd/gomer-uct -i -f assets/www.js-games.de/problem01.txt
```

Use `-t` to set the search duration, for instance `-t 30s`.

The search tree stops growing at 500,000 nodes (about 5 GB of memory) while
simulations go on. Use `-nodes` to change this limit.

Benchmark is available but will take at least 20\*40mn to complete and generate a lot of log files:

```bash
$ go test -tags benchmark -timeout 0 ./cmd/benchmarks
```

There's also a Makefile:

```bash
$ make check
$ make bench
```

## Preliminary results

CMCT on the 20 boards of `assets/www.js-games.de`, one run per board, scored
with the [site's rule](http://js-games.de/eng/games/samegame/lx/rules):

| Run | Time per board | Total |
|---|---|---|
| Previous code | 20mn | 68,836 |
| Previous code | 40mn | 71,026 |
| Current code (`ff95836`) | 20mn | **71,568** |

The current run used ε = 0.03, C = 40, W = 0 and at most 500,000 nodes on a
10 cores Linux/arm64 sandbox with 11 GB of memory. It cleared all 20 boards.
The previous runs are the logs of `test/cmct`, made on another setup and
re-scored with the site's rule. Single boards vary by several hundred points
from run to run: only the totals are meaningful, and one run each is not enough
to tell how much of the gain is due to the code.

20mn per board:

| Board | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|---|
| Previous | 2381 | 3733 | 3005 | 3533 | 3073 | 3907 | 2591 | 3783 | 4573 | 2953 |
| Current | 2269 | 3541 | 2533 | 3437 | 3517 | 3885 | 2801 | 3723 | 4781 | 3171 |

| Board | 11 | 12 | 13 | 14 | 15 | 16 | 17 | 18 | 19 | 20 |
|---|---|---|---|---|---|---|---|---|---|---|
| Previous | 2873 | 3055 | 2865 | 1963 | 3059 | 4643 | 4143 | 4591 | 4357 | 3755 |
| Current | 2893 | 3055 | 3025 | 2649 | 3093 | 4757 | 4689 | 4869 | 4487 | 4393 |

For reference, on what appears to be the same set, [S. Klein, _Attacking
SameGame using Monte-Carlo Tree Search_, KTH,
2015](https://www.diva-portal.org/smash/get/diva2:813153/FULLTEXT01.pdf) reports
78,936 with 16 restarts per board and quotes 78,012 for SP-MCTS and 77,934 for
Nested Monte-Carlo Search. Computing budgets and leftover penalties differ, so
read these as reference points rather than a ranking.

See the [up to date documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/mcs)\
See also the [Clickomania/Samegame boardgame engine documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/chaingame)

**_This is an experimental setup which is currently being studied. Do not use for production purposes._**
