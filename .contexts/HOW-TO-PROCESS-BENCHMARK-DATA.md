# How we are processing benchmark data.

benchmarking framework emits events via specific actions or certain output.

Look at

```json lines
{"Time":"2026-08-09T18:04:15.959709895+03:00","Action":"start","Package":"github.com/sirkon/go-bench-runner/internal/integration"}
{"Time":"2026-08-09T18:04:15.961592436+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"goos: linux\n"}
{"Time":"2026-08-09T18:04:15.961624338+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"goarch: amd64\n"}
{"Time":"2026-08-09T18:04:15.96162799+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"pkg: github.com/sirkon/go-bench-runner/internal/integration\n"}
{"Time":"2026-08-09T18:04:15.961633716+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"cpu: 12th Gen Intel(R) Core(TM) i7-12700K\n"}
{"Time":"2026-08-09T18:04:15.961639471+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy"}
{"Time":"2026-08-09T18:04:15.961641504+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy","Output":"=== RUN   BenchmarkHappy\n"}
{"Time":"2026-08-09T18:04:15.961644983+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy","Output":"BenchmarkHappy\n"}
{"Time":"2026-08-09T18:04:15.961905323+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1"}
{"Time":"2026-08-09T18:04:15.961909995+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1","Output":"=== RUN   BenchmarkHappy/run-1\n"}
{"Time":"2026-08-09T18:04:15.961913067+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1","Output":"BenchmarkHappy/run-1\n"}
{"Time":"2026-08-09T18:04:17.164506909+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1","Output":"BenchmarkHappy/run-1-20         \t    1126\t   1067730 ns/op\t       0 B/op\t       0 allocs/op\n"}
{"Time":"2026-08-09T18:04:17.164538243+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2"}
{"Time":"2026-08-09T18:04:17.164540518+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2","Output":"=== RUN   BenchmarkHappy/run-2\n"}
{"Time":"2026-08-09T18:04:17.164542903+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2","Output":"BenchmarkHappy/run-2\n"}
{"Time":"2026-08-09T18:04:18.184872096+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2","Output":"BenchmarkHappy/run-2-20         \t     100\t  10199111 ns/op\t       1 B/op\t       0 allocs/op\n"}
{"Time":"2026-08-09T18:04:18.184899328+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3"}
{"Time":"2026-08-09T18:04:18.184902837+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3","Output":"=== RUN   BenchmarkHappy/run-3\n"}
{"Time":"2026-08-09T18:04:18.184906103+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3","Output":"BenchmarkHappy/run-3\n"}
{"Time":"2026-08-09T18:04:19.187300413+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3","Output":"BenchmarkHappy/run-3-20         \t      10\t 100204132 ns/op\t       9 B/op\t       0 allocs/op\n"}
{"Time":"2026-08-09T18:04:19.187330226+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"PASS\n"}
{"Time":"2026-08-09T18:04:19.187960276+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"ok  \tgithub.com/sirkon/go-bench-runner/internal/integration\t3.228s\n"}
{"Time":"2026-08-09T18:04:19.187976565+03:00","Action":"pass","Package":"github.com/sirkon/go-bench-runner/internal/integration","Elapsed":3.228}
```

and

```json lines
{"Time":"2026-08-09T18:06:51.109270414+03:00","Action":"start","Package":"github.com/sirkon/go-bench-runner/internal/integration"}
{"Time":"2026-08-09T18:06:51.111342696+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"goos: linux\n"}
{"Time":"2026-08-09T18:06:51.111376011+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"goarch: amd64\n"}
{"Time":"2026-08-09T18:06:51.111378674+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"pkg: github.com/sirkon/go-bench-runner/internal/integration\n"}
{"Time":"2026-08-09T18:06:51.111382534+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"cpu: 12th Gen Intel(R) Core(TM) i7-12700K\n"}
{"Time":"2026-08-09T18:06:51.111386586+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail"}
{"Time":"2026-08-09T18:06:51.111388749+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail","Output":"=== RUN   BenchmarkFail\n"}
{"Time":"2026-08-09T18:06:51.111391491+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail","Output":"BenchmarkFail\n"}
{"Time":"2026-08-09T18:06:51.111717648+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1"}
{"Time":"2026-08-09T18:06:51.111729839+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"=== RUN   BenchmarkFail/1\n"}
{"Time":"2026-08-09T18:06:51.111735409+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"BenchmarkFail/1\n"}
{"Time":"2026-08-09T18:06:51.111862078+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"    fail_test.go:11: benchmark XXX failed\n"}
{"Time":"2026-08-09T18:06:51.111869367+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"--- FAIL: BenchmarkFail/1\n"}
{"Time":"2026-08-09T18:06:51.111873185+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1"}
{"Time":"2026-08-09T18:06:51.111875833+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2"}
{"Time":"2026-08-09T18:06:51.111878469+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"=== RUN   BenchmarkFail/2\n"}
{"Time":"2026-08-09T18:06:51.111880652+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"BenchmarkFail/2\n"}
{"Time":"2026-08-09T18:06:51.112045274+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"    fail_test.go:15: benchmark XXX failed\n"}
{"Time":"2026-08-09T18:06:51.112048523+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"--- FAIL: BenchmarkFail/2\n"}
{"Time":"2026-08-09T18:06:51.112060983+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2"}
{"Time":"2026-08-09T18:06:51.112062978+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail","Output":"--- FAIL: BenchmarkFail\n"}
{"Time":"2026-08-09T18:06:51.112070688+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail"}
{"Time":"2026-08-09T18:06:51.112074529+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"FAIL\n"}
{"Time":"2026-08-09T18:06:51.112198759+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"exit status 1\n"}
{"Time":"2026-08-09T18:06:51.112206742+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"FAIL\tgithub.com/sirkon/go-bench-runner/internal/integration\t0.003s\n"}
{"Time":"2026-08-09T18:06:51.112212293+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Elapsed":0.003}
```

combined

```json lines
{"Time":"2026-08-09T18:33:23.312338427+03:00","Action":"start","Package":"github.com/sirkon/go-bench-runner/internal/integration"}
{"Time":"2026-08-09T18:33:23.314108562+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"goos: linux\n"}
{"Time":"2026-08-09T18:33:23.31414061+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"goarch: amd64\n"}
{"Time":"2026-08-09T18:33:23.314143589+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"pkg: github.com/sirkon/go-bench-runner/internal/integration\n"}
{"Time":"2026-08-09T18:33:23.314146944+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"cpu: 12th Gen Intel(R) Core(TM) i7-12700K\n"}
{"Time":"2026-08-09T18:33:23.314151192+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail"}
{"Time":"2026-08-09T18:33:23.314153329+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail","Output":"=== RUN   BenchmarkFail\n"}
{"Time":"2026-08-09T18:33:23.314155491+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail","Output":"BenchmarkFail\n"}
{"Time":"2026-08-09T18:33:23.314435249+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1"}
{"Time":"2026-08-09T18:33:23.314446894+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"=== RUN   BenchmarkFail/1\n"}
{"Time":"2026-08-09T18:33:23.314451976+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"BenchmarkFail/1\n"}
{"Time":"2026-08-09T18:33:23.314633975+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"    fail_test.go:11: benchmark XXX failed\n"}
{"Time":"2026-08-09T18:33:23.314643629+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1","Output":"--- FAIL: BenchmarkFail/1\n"}
{"Time":"2026-08-09T18:33:23.314648764+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/1"}
{"Time":"2026-08-09T18:33:23.314652062+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2"}
{"Time":"2026-08-09T18:33:23.31465519+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"=== RUN   BenchmarkFail/2\n"}
{"Time":"2026-08-09T18:33:23.314658547+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"BenchmarkFail/2\n"}
{"Time":"2026-08-09T18:33:23.314964997+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"    fail_test.go:15: benchmark XXX failed\n"}
{"Time":"2026-08-09T18:33:23.314974881+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2","Output":"--- FAIL: BenchmarkFail/2\n"}
{"Time":"2026-08-09T18:33:23.314978775+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail/2"}
{"Time":"2026-08-09T18:33:23.31498169+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail","Output":"--- FAIL: BenchmarkFail\n"}
{"Time":"2026-08-09T18:33:23.314987561+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkFail"}
{"Time":"2026-08-09T18:33:23.314990084+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy"}
{"Time":"2026-08-09T18:33:23.314992633+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy","Output":"=== RUN   BenchmarkHappy\n"}
{"Time":"2026-08-09T18:33:23.31499516+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy","Output":"BenchmarkHappy\n"}
{"Time":"2026-08-09T18:33:23.315211315+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1"}
{"Time":"2026-08-09T18:33:23.315216048+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1","Output":"=== RUN   BenchmarkHappy/run-1\n"}
{"Time":"2026-08-09T18:33:23.315219676+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1","Output":"BenchmarkHappy/run-1\n"}
{"Time":"2026-08-09T18:33:24.516469226+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-1","Output":"BenchmarkHappy/run-1-20         \t    1131\t   1061896 ns/op\t       0 B/op\t       0 allocs/op\n"}
{"Time":"2026-08-09T18:33:24.516529794+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2"}
{"Time":"2026-08-09T18:33:24.516532328+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2","Output":"=== RUN   BenchmarkHappy/run-2\n"}
{"Time":"2026-08-09T18:33:24.516534971+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2","Output":"BenchmarkHappy/run-2\n"}
{"Time":"2026-08-09T18:33:25.541741783+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-2","Output":"BenchmarkHappy/run-2-20         \t     100\t  10247269 ns/op\t       1 B/op\t       0 allocs/op\n"}
{"Time":"2026-08-09T18:33:25.541802819+03:00","Action":"run","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3"}
{"Time":"2026-08-09T18:33:25.541804908+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3","Output":"=== RUN   BenchmarkHappy/run-3\n"}
{"Time":"2026-08-09T18:33:25.541807149+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3","Output":"BenchmarkHappy/run-3\n"}
{"Time":"2026-08-09T18:33:26.545447253+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Test":"BenchmarkHappy/run-3","Output":"BenchmarkHappy/run-3-20         \t      10\t 100332814 ns/op\t       9 B/op\t       0 allocs/op\n"}
{"Time":"2026-08-09T18:33:26.545572109+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"FAIL\n"}
{"Time":"2026-08-09T18:33:26.546168983+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"exit status 1\n"}
{"Time":"2026-08-09T18:33:26.546184906+03:00","Action":"output","Package":"github.com/sirkon/go-bench-runner/internal/integration","Output":"FAIL\tgithub.com/sirkon/go-bench-runner/internal/integration\t3.234s\n"}
{"Time":"2026-08-09T18:33:26.546190751+03:00","Action":"fail","Package":"github.com/sirkon/go-bench-runner/internal/integration","Elapsed":3.234}
```

I can state this output is perfectly sufficient for a finite state machine logic.

## Finite state machine.

- We get a stream of events. Each log record is an event.
- We have a stack of benchmarks.

### Action: run

Reactions on `run`:

1. `urgent`, causing our driver to output that running benchmark via style.wip styling.
2.`finish-unclosed`, if we have an unclosed event in our hands AND that event has a name THAT IS NOT A STRICT PREFIX 
  of the `.Benchmark` value from this `run` event, then we scan the collected output for benchmarking result, save the data
  for top of the stack benchmark and remove that last benchmark from the stack. Benchmark that doesn't have any output
  is discarded.
3.`start` puts a new benchmark on the top of the stack.

### Action: pass

- It closes  all currently "running" benchmarks as successful. And cause urgent action output `benchmarks passed in ${elapsed} seconds\n` output via style.success

### Action: fail

`fail` causes a benchmark to be marked failed:

- If it has non-empty "Benchmark" it closes currently running benchmark and register it for error delivery with its collected output.
- If if has empty or missing "Benchmark" it closes ALL currently "running" benchmarks as SUCCESSFUL, using `finish-unclosed` logic.
  Also this should cause urgent action with `benchmarks are failed after ${elapsed} seconds\n` output via style.failed. 

### Action: output

It works within two states.

- `awaiting`, when we are waiting for `start` action.
- `starting`, when we passed `start` AND haven't run any benchmark yet, i.e. there were no `run` events before.
- `running`. It is On when there were `run` actions.

- When it is `awaiting` you do nothing.
- When it is `starting` you extract os/arch/package/cpu and so on info.
- When it is `running` you collects output. But filtering out these lines:
  - `=== Run .*`
  - `--- FAIL\n`
  - `--- FAIL: <BenchmarkName>\n`
  - `FAIL\n`
  - `FAIL\t.*`
  - `exit status 1\n`
  - `<BenchmarkName>\n`

## Implementation details.

**DO NOT USE CHANNELS**, the logic must be synchronous in event handler. Because it is supposed to work like this:

1. Benchmark is completed.
2. Output result into stdout.
3. Stdout processor deals with the result.
4. Start another benchmark.

If you have parallel execution of the data step 3 and step 4 can interleave and the collector running
parallel may cause some performance hit.