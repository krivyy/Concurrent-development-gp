# Concurrent Development - Flu Simulation Across Ireland

**License:** GNU General Public License v3  

## Contributors
* **Shadrach Oboh** (`SO` branch): built the original grid-based SIR simulation and browser visualization, then added the Australia map prototype, vaccination, quarantine, and asymptomatic infections.
* **Isabel Rafter** (`isabel-agent-testing` branch): unique starting positions, collision prevention and automated tests.
* **Adam** (`AD-grid-improvement` branch): grid improvements and the parallel version.
* **Terry** (`TH` and `terry-ireland-serial` branches): wrote an early sequential version, switched the map to Ireland, increased the grid and population, optimised the serial version, and made the parallel version faster.

## Description
This agent-based flu simulation places a population of 100,000 people on a grid shaped like Ireland. People move locally and can transmit flu to nearby people.

The model includes:
* **Susceptible (Green):** Not infected and not vaccinated.
* **Vaccinated (Teal):** Vaccination lowers the chance of catching flu.
* **Symptomatic (Red):** Contagious people with symptoms.
* **Asymptomatic (Amber):** Contagious people without symptoms; they transmit at a lower rate.
* **Recovered (Blue):** People who have recovered and are immune.
* **Quarantine:** Some infected people are quarantined and stay in place until they recover. They can still infect people in the cells next to them. They are shown in the Quarantined count.

Each step, everyone who is not quarantined tries to move one cell in a random direction, but only onto an empty land cell, so there is never more than one person in a cell. A healthy person can catch flu from a sick person in any of the 8 cells around them.

## Simulation Settings
These are the current values in `main.go`:

| Setting | Value |
|---|---|
| Grid | 443 × 582 cells |
| Population | 100,000 people |
| Infected at the start | 25 people |
| Length of a run | 350 steps, then it starts again |
| Chance of catching flu from a sick neighbour | 30% |
| Vaccinated at the start | 25% of the population |
| Vaccination | lowers the chance of catching flu by 80% |
| Infections that are asymptomatic | 30% |
| Asymptomatic spread | 65% of the normal chance |
| Steps until recovery | 75 |
| Chance of quarantining | 70% if symptomatic, 15% if asymptomatic (the people infected at the start all have 70%) |

Recovered people cannot catch flu again.

## How to Run
Serial version:
```bash
go run .
```
Parallel version:
```bash
go run . -parallel
```
Open [http://localhost:8080](http://localhost:8080) in your web browser to view the graphic simulation. The map outline is read from `ireland.json`, which must be in the same folder.

The page asks the server for one step at a time. Use **Pause/Play**, **Step** and **Restart** to control it, and the **Speed** slider to change how many steps are shown per second. The badge on the page shows whether it is running in serial or parallel mode and how many workers it uses.

Run the tests, including the race detector:
```bash
go test ./...
go test -race ./...
```

## Parallel Version

The parallel version (`parallel.go`, `updateAgentsParallel`) does the same job as the serial `updateAgents`, but splits the people into equal chunks and gives each chunk to a worker. The workers are goroutines started once, one per CPU thread (`GOMAXPROCS`), and they wait for jobs on a channel. `parallelFor` hands out the chunks and uses a `sync.WaitGroup` to wait until every chunk is finished before the next phase starts.

Each step runs in phases:

| Phase | Runs on | What it does |
|---|---|---|
| 0 | all workers | Saves everyone's health state and fills the occupancy grid |
| 1 | all workers | Each person picks a random direction and proposes a move into a cell that was empty at the start of the step; illness countdowns are updated |
| 2 | one core | Moves are resolved in person-number order, so if two people want the same cell the lower number wins; the grid is updated for movers |
| 3 | all workers | Finds who gets infected, using the health states saved in Phase 0 |
| 4 | all workers | Applies the new infections |

Why it is safe without locks:
- Each worker only writes to the people in its own chunk, so no two workers write to the same person.
- Infection decisions read the states saved in Phase 0, so results do not depend on which worker finishes first.
- Each chunk has its own random number generator (`workerRandom`), seeded from the main one, so workers never share a generator.
- Clashes over cells are resolved on one core in a fixed order (Phase 2), so the same seed and worker count always give the same result.

`go test -race ./...` checks for data races, and `TestSimulationRepeatableAndValid` checks that a run with the same seed gives the same result and that nobody is lost or doubled up.

The first parallel version did more of each step on one core (picking directions with the shared random number generator and rebuilding the whole grid). Moving those into the parallel phases made it about 2x faster with 16 workers.

## Benchmarking and graphs

Run these commands from the project folder containing `go.mod` and `ireland.json`. Install the Go version specified in `go.mod`, plus Python 3 and pip. On Windows, use `py` in place of `python3` if needed.

1. Run the benchmarks (this creates or replaces `BenchmarkResults/benchmark_results.csv`):

   ```bash
   go run . benchmark
   ```

   By default this measures populations of 25,000, 50,000, 100,000 and 200,000, with five measured iterations of 20 simulation steps each. It compares serial execution with parallel execution using 1, 2, 4, 8 and 16 workers, where supported. Each configuration runs in a separate process so the parallel worker pool has the requested size. A warmup iteration is excluded from the results.

   To customise the run, for example:

   ```bash
   go run . benchmark -sizes 25000,50000,100000,200000 -threads 1,2,4,8,16 -iterations 5 -steps 20 -seed 42 -output BenchmarkResults/benchmark_results.csv
   ```

   Choose worker counts no higher than the available `GOMAXPROCS` shown by your environment; omit `-threads` to select supported defaults. All configurations use the same benchmark-only 576 × 757 grid, which has enough Ireland land cells for 200,000 agents; the regular simulation retains its 443 × 582 grid. To see the available options, run `go run . benchmark -h`.

2. Install the notebook dependencies and launch JupyterLab:

   ```bash
   python3 -m pip install -r BenchmarkResults/benchmark-requirements.txt
   python3 -m jupyterlab
   ```

   Open `BenchmarkResults/benchmark_visualisation.ipynb` and run the cells in order. It reads `benchmark_results.csv` from the same folder. The notebook shows four graphs, each labelled with the CPU it was run on: serial vs parallel time, time by worker count, speed-up (absolute and relative, with the perfect speed-up line) and efficiency. They are also saved in `BenchmarkResults/benchmark_plots/` (`serial_vs_parallel.png`, `parallel_scaling.png`, `speedup.png` and `efficiency.png`). Run the notebook on the same computer that ran the benchmark so the CPU name is correct. Save the notebook after running it so the graphs show on GitHub. You can also run the notebook in VS Code with its Jupyter extension.

Each CSV row records the population, implementation, worker count, iteration, step count, seed, total elapsed milliseconds, the mean for its configuration, machine label, Go version, OS, architecture and logical CPU count. Parallel rows also report absolute speed-up (mean serial time / mean parallel time), relative speed-up (mean one-worker parallel time / mean parallel time), and efficiency (relative speed-up / workers). Relative speed-up and efficiency require a one-worker parallel measurement. These ratios use averages rather than per-iteration ratios. The graphs divide the mean by the number of steps to show milliseconds per step. The serial row uses one execution thread; parallel `threads` records the worker count and corresponding `GOMAXPROCS` setting, not a count of physical CPU cores.

The results in this repository were measured on the team member's machine with the strongest CPU. On a machine with more than 16 threads, add its thread count to `-threads` (for example `-threads 1,2,4,8,16,20`). Record the CPU model, power mode and background workload alongside the results, and close other demanding applications while it runs. Five iterations use five matching seeds per configuration; the one serial configuration is measured five times, not just once.

For a fair comparison, each mode starts each iteration from the same seeded population and simulation seed, and only simulation updates are timed: setup, HTTP, drawing and the warmup are excluded. Both modes use the same fixed initial count of 25 infected agents (or the entire population if smaller) and vaccination rate. Their random number generation and movement rules differ, so their later states are not identical; this measures the existing implementations rather than identical trajectories. The fixed grid also makes small populations less dense. Run on an otherwise idle machine, report the CPU, Go version, settings and number of iterations, and avoid interpreting the result as a benchmark of the entire application.

## Benchmark Results

Measured on an **AMD Ryzen AI 7 350** laptop (8 cores, 16 threads), Windows, Go 1.27.1, using `go run . benchmark` with the default settings: 20 steps per run, 5 timed runs per setting (plus one warm-up run that is not counted), seed 42. The numbers below are the average of the 5 runs. The full results are in `BenchmarkResults/benchmark_results.csv` and the notebook.

### Time per step (ms)

| Population | Serial | 1 worker | 2 workers | 4 workers | 8 workers | 16 workers |
|---|---|---|---|---|---|---|
| 25,000 | 1.14 | 0.99 | 0.70 | 0.67 | 0.60 | 0.51 |
| 50,000 | 2.72 | 2.41 | 1.79 | 1.56 | 1.05 | 0.90 |
| 100,000 | 7.72 | 7.86 | 4.65 | 3.48 | 2.57 | 1.73 |
| 200,000 | 11.86 | 10.57 | 6.19 | 4.49 | 3.54 | 2.59 |

### Speed-up and efficiency for 100,000 people

| Workers | Absolute speed-up (vs serial) | Relative speed-up (vs 1 worker) | Efficiency |
|---|---|---|---|
| 1 | 0.98x | 1.00x | 100% |
| 2 | 1.66x | 1.69x | 84% |
| 4 | 2.22x | 2.26x | 56% |
| 8 | 3.00x | 3.05x | 38% |
| 16 | 4.47x | 4.55x | 28% |

### Speed-up with 16 workers

| Population | Absolute speed-up | Relative speed-up | Efficiency |
|---|---|---|---|
| 25,000 | 2.23x | 1.93x | 12% |
| 50,000 | 3.04x | 2.69x | 17% |
| 100,000 | 4.47x | 4.55x | 28% |
| 200,000 | 4.59x | 4.09x | 26% |

### Graphs

![Serial vs parallel](BenchmarkResults/benchmark_plots/serial_vs_parallel.png)
![Time by worker count](BenchmarkResults/benchmark_plots/parallel_scaling.png)
![Speed-up](BenchmarkResults/benchmark_plots/speedup.png)
![Efficiency](BenchmarkResults/benchmark_plots/efficiency.png)

### Findings

- **The parallel version is faster than the serial version.** With 16 workers it is about 4.5x faster for 100,000 and 200,000 people.
- **More workers is always faster, but each extra worker helps less.** For 100,000 people, 2 workers use 84% of their power, while 16 workers use only 28%. This is Amdahl's law: part of every step still runs on one core (Phase 2, resolving moves), and every phase has to wait for the slowest chunk before the next one starts. As the parallel parts get faster, these fixed costs take up a bigger share of the time.
- **Bigger populations get a bigger speed-up.** With 25,000 people the speed-up is only 2.2x, because each chunk is small and the cost of handing out work and waiting for workers is a big part of the step. With 100,000 or more people there is more real work to split, so that cost matters less.
- **Going past 8 workers still helps, but less.** The CPU has 8 physical cores and 16 threads, so from 9 to 16 workers two workers share a core. Four of its cores are also the smaller, slower Zen 5c cores, so some chunks finish later than others.
- **Parallel on 1 worker is about as fast as serial.** It has the overhead of the worker pool, but it uses a faster random number generator and its own way of resolving moves, so the two roughly balance out.
- **The results were consistent.** The 5 runs of each setting were mostly within about 2-10% of each other.

**Limitations:** the results come from one laptop. Each run is 20 steps, so it measures the early part of an outbreak. The benchmark uses a larger grid (576 × 757) than the normal simulation so that 200,000 people fit.

## Testing and Verification

**Contributor:** Isabel Rafter (`isabel-agent-testing` branch)
**Contributor:** Adam Dowling ('AD-parallel-simulation' branch)

### Overview

Testing was carried out to improve the reliability of agent placement and movement in the flu simulation.

### Initial Agent Placement

The original implementation could assign multiple agents to the same grid cell.

Changes made:
- Extracted the placement logic into `placeAgents()`.
- Used `rng.Perm()` to assign unique starting positions.
- Added a check for insufficient available land cells.

### Movement Collision Prevention

The original movement logic did not check whether another agent occupied the proposed destination.

Changes made:
- Created `isOccupied()` to detect occupied cells.
- Extracted movement into `moveAgent()` and `tryMoveAgent()`.
- Prevented agents from moving into occupied cells.
- Allowed agents to move normally into empty land cells.

### Automated Testing

Six tests are implemented:

- `TestUniqueAgentPositions`
- `TestMoveAgentAvoidsOccupiedCells`
- `TestIsOccupied`
- `TestAgentStaysWhenCellOccupied`
- `TestAgentMovesToEmptyCell`
- `TestSimulationRepeatableAndValid` (runs the serial and parallel versions twice with the same seed and checks the results match, nobody leaves the land and nobody shares a cell)

Run all tests using:

```bash
go test ./... -v
```

**Current checks:** `go test ./...` verifies placement, movement, population counts and repeatability within each mode at a fixed worker count. `go test -race ./...` additionally checks for data races during the exercised simulation steps. The serial and parallel versions use different movement rules and random streams, so matching seeds do not imply matching results between modes or worker counts.

### Software Engineering Concepts

The work involved:
- Unit testing
- Test-Driven Development (TDD)
- Deterministic testing
- Refactoring
- Separation of concerns

### Further Work

The checks cover the exercised steps; longer runs, different population sizes and worker configurations can receive additional coverage.


## Ireland Map and Serial Optimisation

**Contributor:** Terry (`TH` and `terry-ireland-serial` branches)

### Changes made
- Replaced the Australia outline with an outline of Ireland, loaded from `ireland.json`.
- Increased the grid size and the population to 100,000 people.
- Worked out which cells are land once at startup (`landMask`), instead of testing the coastline on every move.
- Added an occupancy grid (`occupied`) so checking whether a cell is free is a single lookup instead of a loop over every person.
- Infection now only checks the 8 cells around each healthy person, instead of every sick person.
- The page now asks the server for one step at a time, because sending every step at once was too large at this population size.

### Further Work
- Compare serial and parallel timings across machines and report the different movement rules when interpreting results.
