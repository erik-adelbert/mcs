# Makefile for mcs

SHELL := /bin/bash

check :
	go run ./cmd/gomer-uct -f assets/www.js-games.de/problem01.txt

bench :
	go test -tags benchmark -v -timeout 0 ./cmd/benchmarks

clean :
	rm -f cmd/benchmarks/*.log
