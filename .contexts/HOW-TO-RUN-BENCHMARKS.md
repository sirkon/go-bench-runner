# How we start and control benchmarks

1. We create filter regex. Filter builder will be made further.
2. We start `go test -run='^$' -bench=$EXPR$ -json <PATH>` in a subprocess.
3. We parse output and show what benchmark is currently running.
4. We collect benchmark results: no of passes + time per pass + allocation sizes and no of allocs if presented. And standard run info - system, arch, package and cpu.

You can use benchmark from @~/Soures/mine/blog/internal/benching