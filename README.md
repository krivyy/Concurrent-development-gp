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

**The committed results are in `BenchmarkResults/isabel_results.csv` (Intel Core i9-13900H, the main results) and `BenchmarkResults/terry_results.csv` (AMD Ryzen AI 7 350). Running `go run . benchmark` without `-output` writes `BenchmarkResults/benchmark_results.csv`.** Use a separate filename for each machine to preserve the existing results.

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

The notebook is set to the main results: `CSV_PATH` is `isabel_results.csv` and `CPU_NAME` is `Intel Core i9-13900H`. To view another results file, change both in the first code cell (for example `terry_results.csv` and `AMD Ryzen AI 7 350`), and set `OUTPUT_DIR` to a separate folder so the committed graphs are not replaced. To label results measured on the computer running the notebook, use `CPU_NAME = detect_cpu_name()`. Paths are relative to the notebook's working directory. It displays four graphs and saves them as PNG files.

Run the benchmark separately on each machine with matching settings, different machine labels and different output filenames. Record CPU model, power mode and background workload, and close other demanding applications during measurement. Results describe the existing simulation implementations, not the performance of the full browser application.

## Benchmark results

The main results were measured on an **Intel Core i9-13900H** laptop (14 cores: 6 performance cores and 8 efficiency cores, 20 logical threads), Windows, Go 1.27.2. The run used the default population sizes, worker counts 1, 2, 4, 8, 16 and 20, seed 42, 20 steps and five timed iterations per setting, plus an excluded warmup. The tables show averages; the complete measurements are in [isabel_results.csv](BenchmarkResults/isabel_results.csv), and the notebook and graphs use these results.

### Average time per step (ms)

| Population | Serial | 1 worker | 2 workers | 4 workers | 8 workers | 16 workers | 20 workers |
|---|---:|---:|---:|---:|---:|---:|---:|
| 25,000 | 1.26 | 1.67 | 1.06 | 1.23 | 1.03 | 1.22 | 1.11 |
| 50,000 | 3.17 | 3.66 | 2.02 | 2.08 | 1.84 | 1.71 | 1.56 |
| 100,000 | 8.95 | 9.56 | 5.48 | 3.97 | 3.20 | 3.07 | 3.24 |
| 200,000 | 13.48 | 12.80 | 6.91 | 6.19 | 4.46 | 3.82 | 3.65 |

### Speed-up and efficiency at 100,000 agents

| Workers | Absolute speed-up vs serial | Relative speed-up vs 1 worker | Efficiency |
|---|---:|---:|---:|
| 1 | 0.94× | 1.00× | 100% |
| 2 | 1.63× | 1.75× | 87% |
| 4 | 2.26× | 2.41× | 60% |
| 8 | 2.79× | 2.99× | 37% |
| 16 | 2.91× | 3.11× | 19% |
| 20 | 2.77× | 2.96× | 15% |

### Results with 20 workers

| Population | Absolute speed-up | Relative speed-up | Efficiency |
|---|---:|---:|---:|
| 25,000 | 1.13× | 1.50× | 8% |
| 50,000 | 2.03× | 2.34× | 12% |
| 100,000 | 2.77× | 2.96× | 15% |
| 200,000 | 3.70× | 3.51× | 18% |

### Best absolute speed-up for each population

| Population | Best speed-up vs serial | Workers |
|---|---:|---:|
| 25,000 | 1.22× | 8 |
| 50,000 | 2.03× | 20 |
| 100,000 | 2.91× | 16 |
| 200,000 | 3.70× | 20 |

**Findings for this run:**

- **The parallel version is faster than the serial version** once it has 2 or more workers, reaching **3.70×** at 200,000 agents with 20 workers and **2.91×** at 100,000 agents with 16 workers.
- **Larger populations gain more.** At 25,000 agents the best speed-up is only 1.22×, because each chunk is small and the cost of handing out work and waiting between phases is a large share of each step.
- **Most of the gain comes from the first 8 workers.** At 100,000 agents, efficiency falls from 87% with 2 workers to 37% with 8 and 15% with 20, and 20 workers was slightly slower than 16. Part of every step still runs on one core (resolving moves), and every phase waits for its slowest chunk before the next one starts (Amdahl's law).
- **The CPU mixes fast and slow cores.** Every worker gets an equal-sized chunk of agents, so chunks on the slower efficiency cores finish later and the other workers wait for them. Above 12 workers, the extra workers also run on efficiency cores or share performance cores. Handing out work in smaller pieces as workers become free would balance this better, at the cost of more coordination.
- **Parallel with 1 worker is slower than serial** up to 100,000 agents (0.75× to 0.94×), because it still pays for the phases and the worker pool with no second core to share the work.
- **Most runs were consistent:** for most settings the five runs were within about 5% of one another, but a few varied by up to about 29%, so small differences between neighbouring worker counts should not be over-read.

These results cover the first 20 steps of an outbreak. The serial and parallel versions can follow different trajectories, and the benchmark grid differs from the application's grid. Longer runs are useful further work.

View the generated graphs: [serial vs parallel](BenchmarkResults/benchmark_plots/serial_vs_parallel.png) · [time by worker count](BenchmarkResults/benchmark_plots/parallel_scaling.png) · [speed-up](BenchmarkResults/benchmark_plots/speedup.png) · [efficiency](BenchmarkResults/benchmark_plots/efficiency.png).

### Second machine: AMD Ryzen AI 7 350

The same benchmark (same settings, worker counts up to 16) was also run on an **AMD Ryzen AI 7 350** laptop (8 cores, 16 logical threads), Windows, Go 1.27.1. The complete measurements are in [terry_results.csv](BenchmarkResults/terry_results.csv).

#### Average time per step (ms)

| Population | Serial | 1 worker | 2 workers | 4 workers | 8 workers | 16 workers |
|---|---:|---:|---:|---:|---:|---:|
| 25,000 | 1.14 | 0.99 | 0.69 | 0.67 | 0.59 | 0.51 |
| 50,000 | 2.72 | 2.41 | 1.78 | 1.55 | 1.05 | 0.89 |
| 100,000 | 7.72 | 7.86 | 4.65 | 3.48 | 2.57 | 1.73 |
| 200,000 | 11.86 | 10.57 | 6.19 | 4.48 | 3.54 | 2.58 |

#### Results with 16 workers

| Population | Absolute speed-up | Relative speed-up | Efficiency |
|---|---:|---:|---:|
| 25,000 | 2.23× | 1.93× | 12% |
| 50,000 | 3.04× | 2.69× | 17% |
| 100,000 | 4.47× | 4.55× | 28% |
| 200,000 | 4.59× | 4.09× | 26% |

**Comparing the two machines:** the AMD laptop has fewer threads but scaled better, reaching 4.47× at 100,000 agents against 2.91× on the Intel laptop, and its speed-up kept rising up to 16 workers. Its smaller cores are a lower-clocked version of the same core design, while the Intel efficiency cores are a different, slower design, so equal-sized chunks are less evenly matched on the Intel CPU. This shows that the number of threads alone does not decide the speed-up: how evenly the work is shared across the cores matters too.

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
- **Adam** (`AD-grid-improvement`, `AD-parallel-simulation`): worked on an early grid improvement to display a more realistic population representation, and an early parallel version. Made small update to index in parallel branch.
- **Terry** (`TH`, `terry-ireland-serial`): wrote an early sequential version, introduced the Ireland map, increased the grid and population, optimised the serial version and improved parallel performance.

## Licence

[GNU General Public License v3](LICENSE).
