# mcs
mcs is a Golang package implementing CMCT, a Concurrent Monte-Carlo Search for Trees akin to a concurrent UCT.

```bash
$ git clone https://github.com/erik-adelbert/mcs.git
$ cd mcs
$ go run ./cmd/gomer-uct -i -f assets/www.js-games.de/problem01.txt
```

Use `-t` to set the search duration, for instance `-t 30s`. Ctrl-C stops the
search earlier and keeps the best game found so far.

`gomer-uct`, `gomer-cmct` and `gomer-meta` also play clickomania, where the only
goal is to clear the board, with `-rules clickomania`. These solutions are only
saved when `-save` names a directory.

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

### Nested Rollout Policy Adaptation

`gomer-nrpa` runs [NRPA](https://www.lamsade.dauphine.fr/~cazenave/papers/policyNRPA.pdf)
instead, which learns a playout policy while it searches. Same boards, same
machine, one run of 16mn per board, all boards cleared:

| Run | Total |
|---|---|
| CMCT, 16 restarts | 74,448 |
| NRPA, one search of level 3 per worker, taboo color banned | 81,246 |
| NRPA, a single search of level 4, taboo color penalized (`ca80235`) | **84,410** |

The last two runs also differ by the speed of the code, about five times faster
in the last one. Its settings are now the defaults, along with the hints below:

```bash
$ go run ./cmd/gomer-nrpa -t 16m -f assets/www.js-games.de/problem01.txt
```

| Board | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|---|
| NRPA, level 3 | 3141 | 3899 | 3491 | 4033 | 4333 | 4783 | 2789 | 3959 | 4949 | 3421 |
| NRPA, level 4 | 3263 | 3985 | 3737 | 4065 | 4361 | 4909 | 2993 | 4515 | 5047 | 3795 |
| Best found | 3387 | 4011 | 4075 | 4201 | 4371 | 4953 | 3397 | 4643 | 5047 | 3853 |

| Board | 11 | 12 | 13 | 14 | 15 | 16 | 17 | 18 | 19 | 20 |
|---|---|---|---|---|---|---|---|---|---|---|
| NRPA, level 3 | 3239 | 3419 | 3141 | 3101 | 3281 | 5343 | 5097 | 5359 | 5285 | 5183 |
| NRPA, level 4 | 3445 | 3503 | 3297 | 3153 | 3793 | 5495 | 5101 | 5419 | 5307 | 5227 |
| Best found | 3865 | 3835 | 3899 | 3467 | 4277 | 5503 | 5103 | 5483 | 5365 | 5265 |

The last row is the content of `solutions/`, 88,000 in total. It's the best of
many runs, more than 20 on some boards, some of them longer or with other
settings chosen on these same boards: don't compare it with the single runs above.

The search avoids playing the most frequent color, to clear it in one go at the
end, but this isn't always the best one to keep, above all when several colors
are as frequent. Use `-taboo` to choose it, for instance `-taboo V`, and
`-penalty inf` to ban it altogether, which is better on some boards.

The search also starts with hints about good moves, learned from the games it
played on 1,000 random boards, as proposed by
[Cazenave](https://arxiv.org/abs/2401.10431): put off the groups which move no
other block, for instance. On boards 13 and 15, they brought 60 points on average
in short runs of a million games, which they slow down by 5 to 8%. Use `-hints 0`
to do without them.

With `-shape -hints 4`, the hints also look at what surrounds the groups. The
search plays about a quarter fewer games, and wasn't better on average in 16mn
runs on four boards, but it found the best solutions of 14 of the 20 boards.

Runs still vary by up to 400 points on a single board. For reference,
[Negrevergne and Cazenave](https://www.lamsade.dauphine.fr/~bnegrevergne/webpage/documents/2017_nrpa.pdf)
report 83,050 with a distributed NRPA, in 2 hours per board on 160 cores.

### Solutions

The best solution found for each problem is kept in `solutions/`: the commands
replace it when they find a better one. Use `-save` to choose another directory,
or `-save ""` to disable this.

See the [up to date documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/mcs)\
See also the [NRPA documentation](https://godoc.org/github.com/erik-adelbert/mcs/pkg/nrpa)\
and the [Clickomania/Samegame boardgame engine documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/chaingame)

**_This is an experimental setup which is currently being studied. Do not use for production purposes._**
