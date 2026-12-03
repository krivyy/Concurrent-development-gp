# Flu Spread Simulation Across Ireland

An agent-based flu simulation built for Concurrent Development. The program models people moving across an Ireland-shaped grid, tracks infections and recovery, and displays the simulation in a browser. It provides serial and parallel implementations so their performance can be compared.

## Contents

- [Getting started](#getting-started)
- [How the simulation works](#how-the-simulation-works)
- [Serial and parallel implementations](#serial-and-parallel-implementations)
- [Tests and correctness](#tests-and-correctness)
- [Benchmarking and visualisation](#benchmarking-and-visualisation)
- [Benchmark results](#benchmark-results)
- [Project files](#project-files)
- [Contributors](#contributors)

## Getting started

Install the Go version specified in [go.mod](go.mod). Run the following commands from the project folder; `ireland.json` must be present in that folder.

Start the serial simulation:

```bash
go run .
```

Or start the parallel simulation:

```bash
go run . -parallel
```

Open [http://localhost:8080](http://localhost:8080). The page shows the current mode, population counts and map. Use **Pause/Play**, **Step**, **Restart** and the **Speed** slider to control the simulation. Restart creates a new random population. Stop the server with `Ctrl+C` in the terminal.

## How the simulation works

Each agent represents a person on a land cell. An occupancy grid prevents two agents from sharing a cell. On each step, people who are not quarantined attempt to move locally; susceptible people can catch flu from infected people in neighbouring cells. Infected people eventually recover and cannot be reinfected in this model.

| State or property | Display | Meaning |
|---|---|---|
| Susceptible | Green | A person who can catch flu. |
| Vaccinated | Teal when susceptible | Vaccination reduces the chance of infection; vaccinated people can still become infected. |
| Symptomatic | Red | An infected person who can transmit flu. |
| Asymptomatic | Amber | An infected person without symptoms who can also transmit flu, at a lower rate. |
| Recovered | Blue | A person who has recovered and cannot catch flu again. |
| Quarantined | Included in the quarantine count | A quarantined person stays in place until recovery and can still infect neighbouring people. |

Vaccination and quarantine are properties in addition to health states, so their counts overlap with the health-state counts. For vaccinated people who are infected or recovered, the map displays the health-state colour.

### Default settings

The normal simulation uses these values from `main.go`:

| Setting | Value |
|---|---:|
| Grid | 443 × 582 cells |
| Population | 100,000 |
| Initially infected | 25 |
| Steps per run | 350, then a new run starts |
| Base infection chance per symptomatic neighbour | 30% per step |
| Vaccinated at the start | 25% of the population |
| Vaccine risk reduction | 80% |
| Asymptomatic infections | 30% of new infections |
| Asymptomatic transmission | 65% of the base chance |
| Recovery | 75 steps |
| Quarantine for new infections | 70% symptomatic; 15% asymptomatic |

The initially infected agents each have a 70% quarantine chance, including those assigned an asymptomatic state. These values are simulation assumptions, not clinical estimates.

## Serial and parallel implementations

Both versions save agents' health states at the start of each step, process movement and recovery, check for infections, and apply new infections. A newly infected agent cannot transmit until a later step.

**Serial** (`updateAgents` in [main.go](main.go)) processes agents in order. It updates the occupancy grid after each move, so a later agent can move into a cell vacated earlier in the same step. The land mask and occupancy grid make land and neighbour checks efficient.

**Parallel** (`updateAgentsParallel` in [parallel.go](parallel.go)) splits agents into chunks handled by a reusable pool of Go goroutines. The pool uses `GOMAXPROCS` workers, a channel distributes jobs, and a `sync.WaitGroup` waits for each phase to finish:

1. Save starting health states and fill the occupancy grid in parallel.
2. Propose moves and update recovery in parallel, using per-chunk random generators.
3. Resolve competing moves in agent order on one execution path and update occupancy; the lower agent index wins a contested destination.
4. Check for infections in parallel using the saved health states.
5. Apply new infections in parallel.

Each worker writes to its own agents and buffer entries. Movement proposals use a snapshot of occupied cells from the start of the step, and conflicts are resolved before infection checking. The HTTP handler also uses a mutex to protect shared simulation state from simultaneous requests.

The implementations use different movement rules and random streams. Starting with the same seed does **not** guarantee identical trajectories between serial and parallel modes or across worker counts. Repeatability is checked within each mode with a fixed seed and worker configuration.

## Tests and correctness

Run the tests and the Go race detector from the project folder:

```bash
go test ./... -v
go test -race ./...
```

The tests in [main_test.go](main_test.go) cover unique starting positions, occupancy lookups, movement into empty and occupied cells, and repeated serial and parallel runs with the same seed. The simulation test checks 100,000 agents for valid land positions, unique cells and health-state totals during the exercised steps. The race detector checks for data races in the code exercised by the tests; it does not prove that all possible executions are race-free.

Additional verification completed on 3 December 2026 includes:

- Validation of agent references within the serial occupancy grid.
- Detection of stale occupancy entries.
- Verification of quarantine and recovery behaviour in both
  serial and parallel implementations.
- Verification of recovery for symptomatic and asymptomatic agents.
- Confirmation that quarantined agents remain stationary and
  are released from quarantine upon recovery.

The parallel implementation maintains its own local occupancy
buffer. Its occupancy correctness is checked indirectly through
agent position and population integrity tests.

Future testing opportunities include immunity against reinfection,
vaccination behaviour and direct validation of the parallel
occupancy buffer.

## Benchmarking and visualisation

The benchmark runner measures simulation update time for serial and parallel modes. It excludes population setup, the browser, HTTP, drawing and one warmup iteration. Each configuration runs in a separate process so the parallel worker pool has the requested size.

By default, it measures **25,000, 50,000, 100,000 and 200,000 agents**, with **five measured iterations of 20 steps** per configuration. Parallel worker counts are 1, 2, 4, 8 and 16 where supported by the machine's `GOMAXPROCS` setting. Each iteration starts from a seeded population; matching configurations use matching seeds.

The benchmark uses a **576 × 757** grid for every population size so that 200,000 agents fit. The normal application uses the smaller grid listed above. The fixed grid also means that smaller populations are less dense.

### Run the benchmark

From the project folder, choose an output file for your machine:

```bash
go run . benchmark -machine laptop -output BenchmarkResults/laptop_results.csv
```

To specify settings explicitly:

```bash
go run . benchmark -sizes 25000,50000,100000,200000 -threads 1,2,4,8,16 -iterations 5 -steps 20 -seed 42 -machine laptop -output BenchmarkResults/laptop_results.csv
```

Select worker counts no higher than the available `GOMAXPROCS`; omit `-threads` to select the supported defaults. On a machine with more available logical threads, an additional count can be supplied, for example `-threads 1,2,4,8,16,20`. See `go run . benchmark -h` for options.

**The default output path is `BenchmarkResults/benchmark_results.csv`, which contains the committed results below. Running `go run . benchmark` without `-output` replaces that file.** Use a separate filename for each machine to preserve the existing results.

The CSV records each iteration's elapsed time, the configuration average, population, mode, workers, steps, seed and machine details. Parallel rows also include:

- **Absolute speed-up:** mean serial time ÷ mean parallel time.
- **Relative speed-up:** mean one-worker parallel time ÷ mean parallel time.
- **Efficiency:** relative speed-up ÷ worker count. Multiply by 100 for a percentage.

Relative speed-up and efficiency require a one-worker parallel measurement. Ratios use the configuration averages. The graphs show average milliseconds **per step** by dividing the average run time by the number of steps.

### Open the notebook

Install Python 3 and the plotting dependencies, then launch JupyterLab:

```bash
python3 -m pip install -r BenchmarkResults/benchmark-requirements.txt
python3 -m jupyterlab
```

On Windows, use `py` in place of `python3` if needed. Open [benchmark_visualisation.ipynb](BenchmarkResults/benchmark_visualisation.ipynb) and run its cells in order. It can also be opened with the Jupyter extension in VS Code.

In the first code cell, set `CSV_PATH` to the results file and `OUTPUT_DIR` to a separate folder for that machine. Paths are relative to the notebook's working directory; check the current directory if a file is not found. The notebook detects the CPU of the computer running it: when analysing another machine's results, set `CPU_NAME` to the machine that produced the CSV. It displays four graphs and saves them as PNG files.

Run the benchmark separately on each machine with matching settings, different machine labels and different output filenames. Record CPU model, power mode and background workload, and close other demanding applications during measurement. Results describe the existing simulation implementations, not the performance of the full browser application.

## Benchmark results

The committed results were measured on an **AMD Ryzen AI 7 350** laptop (8 cores, 16 logical threads), Windows, Go 1.27.1. The run used the default population sizes and worker counts, seed 42, 20 steps and five timed iterations per setting, plus an excluded warmup. The tables show averages; the complete measurements are in [benchmark_results.csv](BenchmarkResults/benchmark_results.csv).

### Average time per step (ms)

| Population | Serial | 1 worker | 2 workers | 4 workers | 8 workers | 16 workers |
|---|---:|---:|---:|---:|---:|---:|
| 25,000 | 1.14 | 0.99 | 0.70 | 0.67 | 0.60 | 0.51 |
| 50,000 | 2.72 | 2.41 | 1.79 | 1.56 | 1.05 | 0.90 |
| 100,000 | 7.72 | 7.86 | 4.65 | 3.48 | 2.57 | 1.73 |
| 200,000 | 11.86 | 10.57 | 6.19 | 4.49 | 3.54 | 2.59 |

### Speed-up and efficiency at 100,000 agents

| Workers | Absolute speed-up vs serial | Relative speed-up vs 1 worker | Efficiency |
|---|---:|---:|---:|
| 1 | 0.98× | 1.00× | 100% |
| 2 | 1.66× | 1.69× | 84% |
| 4 | 2.22× | 2.26× | 56% |
| 8 | 3.00× | 3.05× | 38% |
| 16 | 4.47× | 4.55× | 28% |

### Results with 16 workers

| Population | Absolute speed-up | Relative speed-up | Efficiency |
|---|---:|---:|---:|
| 25,000 | 2.23× | 1.93× | 12% |
| 50,000 | 3.04× | 2.69× | 17% |
| 100,000 | 4.47× | 4.55× | 28% |
| 200,000 | 4.59× | 4.09× | 26% |

**Findings for this run:** parallel execution with 16 workers was approximately 4.5× faster than serial at 100,000 and 200,000 agents. Increasing workers reduced mean time for each measured population, but efficiency fell as worker count increased. Serial work, worker coordination and waiting between phases can limit scaling. The absolute speed-up was smaller at 25,000 agents, where coordination costs may account for a larger share of the work. The five measured runs for each setting were mostly within approximately 2–10% of one another.

These results cover one laptop and the first 20 steps of an outbreak. The serial and parallel versions can follow different trajectories, and the benchmark grid differs from the application's grid. Measurements on other machines and longer runs are useful further work.

View the generated graphs: [serial vs parallel](BenchmarkResults/benchmark_plots/serial_vs_parallel.png) · [time by worker count](BenchmarkResults/benchmark_plots/parallel_scaling.png) · [speed-up](BenchmarkResults/benchmark_plots/speedup.png) · [efficiency](BenchmarkResults/benchmark_plots/efficiency.png).


### Additional benchmark results

A smaller benchmark was conducted on a second Windows laptop using 25,000 agents, seed 42, 20 steps and three timed iterations per setting, plus an excluded warmup.

#### Average time per step (ms)

| Population | Serial | 1 worker | 2 workers | 4 workers |
|---|---:|---:|---:|---:|
| 25,000 | 1.254 | 1.656 | 1.283 | 1.201 |

#### Speed-up and efficiency at 25,000 agents

| Workers | Absolute speed-up vs serial | Relative speed-up vs 1 worker | Efficiency |
|---|---:|---:|---:|
| 1 | 0.76× | 1.00× | 100% |
| 2 | 0.98× | 1.29× | 65% |
| 4 | 1.04× | 1.38× | 34% |

Findings for this run: parallel execution with one worker was slower than serial execution. Increasing the worker count reduced mean execution time, but efficiency fell. The four-worker configuration achieved a small improvement over serial execution. Coordination and synchronisation costs may account for a larger share of the work at this population size.

These results verify benchmark execution on a second machine but are limited to one population size and three measured iterations per setting.

The complete measurements are available in [isabel_verification.csv](BenchmarkResults/isabel_verification.csv).

## Project files

| File or folder | Purpose |
|---|---|
| [main.go](main.go) | Server, simulation state, serial updates and map processing. |
| [parallel.go](parallel.go) | Parallel worker pool and simulation updates. |
| [index.html](index.html) | Browser visualisation and controls. |
| [ireland.json](ireland.json) | Ireland map outline. |
| [main_test.go](main_test.go) | Placement, movement and simulation correctness tests. |
| [benchmark.go](benchmark.go) | Benchmark runner and CSV export. |
| [BenchmarkResults](BenchmarkResults/) | Results CSV, notebook, plotting dependencies and generated graphs. |
| [docs/IDEAS_AND_DECISIONS.md](docs/IDEAS_AND_DECISIONS.md) | Development ideas and design decisions. |

## Contributors

- **Shadrach Oboh** (`SO`): built the original grid-based SIR simulation and browser visualisation, then added the Australia map prototype, vaccination, quarantine and asymptomatic infections.
- **Isabel Rafter** (`isabel-agent-testing`, `isabel-final-verification`): added unique starting positions, collision prevention and automated tests, extended serial occupancy validation and recovery testing for both implementations, and independently verified the benchmarking framework.
- **Adam** (`AD-grid-improvement`): worked on grid improvements and the parallel version.
- **Terry** (`TH`, `terry-ireland-serial`): wrote an early sequential version, introduced the Ireland map, increased the grid and population, optimised the serial version and improved parallel performance.

## Licence

[GNU General Public License v3](LICENSE).
