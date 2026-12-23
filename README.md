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

See the [up to date documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/mcs)\
See also the [Clickomania/Samegame boardgame engine documentation.](https://godoc.org/github.com/erik-adelbert/mcs/pkg/chaingame)

**_This is an experimental setup which is currently being studied. Do not use for production purposes._**
