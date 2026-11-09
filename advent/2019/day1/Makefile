.PHONY: all
all: solve c-solve go-solve


solve:
	rustc solve.rs

go-solve: solve.go
	go build -o $@ solve.go

c-solve: solve.c
	$(CC) solve.c -o $@

zig-solve: solve.zig
	zig build-exe --name $@ $<
