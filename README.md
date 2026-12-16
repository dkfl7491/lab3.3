# Lab 3 — variant 6
Ubuntu: g++, Boost.Test, Google Test, Catch2 v3, Go, Python 3, make.
Run `make check` for all full suites and isolated probing modes. Each implementation file must exceed 85%; isolated runs check OpenTable.h/open.go only (including the other mode's unexecuted code in the denominator). The package-wide percentage in isolated Go runs is not the mode percentage.
`make lint`, `make sanitize`, `make -C cpp benchmark`, `./cpp/benchmark`, `(cd go && go test -bench=. -benchmem -run='^$' ./...)`.
No old coverage files or binaries are included. Generate fresh reports with make check. Boost and standard Go verified in the build environment; Google Test, Catch2 and testify require local verification.
