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
| Single search (`ff95836`) | 20mn | 71,568 |
| 16 restarts (`ef56477`) | 16mn | **74,448** |

Both current runs used ε = 0.03, C = 40, W = 0 on a 10 cores Linux/arm64
sandbox with 11 GB of memory, and cleared all 20 boards. The single search grew
one tree of at most 500,000 nodes. The restarts run splits the time into 16
searches of one minute, each with its own tree of at most 250,000 nodes, and
keeps the best game:

```bash
$ go run ./cmd/gomer-meta -restarts 16 -nodes 250000 -t 16m -f assets/www.js-games.de/problem01.txt
```

`ef56477` also selects moves faster and runs more samplers than `ff95836`, which
made no measurable difference to the scores of short runs. The previous runs are
the logs of `test/cmct`, made on another setup and re-scored with the site's
rule. Single boards vary by several hundred points from run to run: rely on the
totals, bearing in mind that each comes from a single run.

Per board, the previous and single searches took 20mn, the restarts 16mn:

| Board | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|---|
| Previous | 2381 | 3733 | 3005 | 3533 | 3073 | 3907 | 2591 | 3783 | 4573 | 2953 |
| Single | 2269 | 3541 | 2533 | 3437 | 3517 | 3885 | 2801 | 3723 | 4781 | 3171 |
| Restarts | 2559 | 3741 | 2979 | 3569 | 3859 | 3923 | 2891 | 3881 | 4609 | 3287 |

| Board | 11 | 12 | 13 | 14 | 15 | 16 | 17 | 18 | 19 | 20 |
|---|---|---|---|---|---|---|---|---|---|---|
| Previous | 2873 | 3055 | 2865 | 1963 | 3059 | 4643 | 4143 | 4591 | 4357 | 3755 |
| Single | 2893 | 3055 | 3025 | 2649 | 3093 | 4757 | 4689 | 4869 | 4487 | 4393 |
| Restarts | 3095 | 3093 | 3081 | 2589 | 3383 | 4863 | 4825 | 4767 | 4851 | 4603 |

For reference, on what appears to be the same set, [S. Klein, _Attacking
SameGame using Monte-Carlo Tree Search_, KTH,
2015](https://www.diva-portal.org/smash/get/diva2:813153/FULLTEXT01.pdf) reports
78,936 with 16 restarts per board and quotes 78,012 for SP-MCTS and 77,934 for
Nested Monte-Carlo Search. Computing budgets and leftover penalties differ, so
read these as reference points rather than a ranking.

The best solution found for each problem is kept in `solutions/`: the commands
replace it when they find a better one. Use `-save` to choose another directory,
or `-save ""` to disable this.

See the [up to date documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/mcs)\
See also the [Clickomania/Samegame boardgame engine documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/chaingame)

**_This is an experimental setup which is currently being studied. Do not use for production purposes._**
