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
```bash
go run .
```
Open [http://localhost:8080](http://localhost:8080) in your web browser to view the graphic simulation. The map outline is read from `ireland.json`, which must be in the same folder.

The page asks the server for one step at a time. Use **Pause/Play**, **Step** and **Restart** to control it, and the **Speed** slider to change how many steps are shown per second.

## Benchmarking and graphs

Run these commands from the project folder containing `go.mod` and `ireland.json`. Install the Go version specified in `go.mod`, plus Python 3 and pip. On Windows, use `py` in place of `python3` if needed.

1. Run the benchmarks (this creates or replaces `BenchmarkResults/benchmark_results.csv`):

   ```bash
   go run . benchmark
   ```

   By default this measures populations of 25,000, 50,000, 100,000 and 200,000, with five measured iterations of 20 simulation steps each. It compares serial execution with parallel execution using 1, 2, 4, 8 and 16 workers, where supported. Each configuration runs in a separate process so the parallel worker pool has the requested size. A warmup iteration is excluded from the results.

   To customise the run, for example:

   ```bash
   go run . benchmark -sizes 25000,50000,100000,200000 -threads 1,2,4,8,16 -iterations 5 -steps 20 -seed 42 -machine laptop -output BenchmarkResults/laptop_results.csv
   ```

   Choose worker counts no higher than the available `GOMAXPROCS` shown by your environment; omit `-threads` to select supported defaults. All configurations use the same benchmark-only 576 × 757 grid, which has enough Ireland land cells for 200,000 agents; the regular simulation retains its 443 × 582 grid. To see the available options, run `go run . benchmark -h`.

2. Install the notebook dependencies and launch JupyterLab:

   ```bash
   python3 -m pip install -r BenchmarkResults/benchmark-requirements.txt
   python3 -m jupyterlab
   ```

   Open `BenchmarkResults/benchmark_visualisation.ipynb` and run the cells in order. Set `CSV_PATH` in the first code cell to the results file from the machine with the strongest CPU; the graphs in the notebook use that machine's results. The graphs appear in the notebook and are also saved as `BenchmarkResults/benchmark_plots/serial_vs_parallel.png` and `BenchmarkResults/benchmark_plots/parallel_scaling.png` at 300 DPI. Change `OUTPUT_DIR` to use another folder. You can also run the notebook in VS Code with its Jupyter extension.

Each CSV row records the population, implementation, worker count, iteration, step count, seed, total elapsed milliseconds, the mean for its configuration, machine label, Go version, OS, architecture and logical CPU count. Parallel rows also report absolute speed-up (mean serial time / mean parallel time), relative speed-up (mean one-worker parallel time / mean parallel time), and efficiency (relative speed-up / workers). Relative speed-up and efficiency require a one-worker parallel measurement. These ratios use averages rather than per-iteration ratios. The graphs divide the mean by the number of steps to show milliseconds per step. The serial row uses one execution thread; parallel `threads` records the worker count and corresponding `GOMAXPROCS` setting, not a count of physical CPU cores.

Run separately on each machine, with different `-machine` labels and output filenames; generate graphs from each CSV separately. Record the CPU model, power mode and background workload alongside the CSV. Five iterations use five matching seeds per configuration; the one serial configuration is measured five times, not just once.

Each team member runs the benchmark on their own computer and saves their own results file in `BenchmarkResults`, named after them, for example:

```bash
go run . benchmark -steps 100 -machine terry -output BenchmarkResults/terry_results.csv
```

On a machine with more than 16 threads, add `-threads 1,2,4,8,16,20` (using that machine's thread count). Use the same steps, sizes and seed on every machine, note your CPU model, and close other demanding applications while it runs.

For a fair comparison, each mode starts each iteration from the same seeded population and simulation seed, and only simulation updates are timed: setup, HTTP, drawing and the warmup are excluded. Both modes use the same fixed initial count of 25 infected agents (or the entire population if smaller) and vaccination rate. Their random number generation and movement rules differ, so their later states are not identical; this measures the existing implementations rather than identical trajectories. The fixed grid also makes small populations less dense. Run on an otherwise idle machine, report the CPU, Go version, settings and number of iterations, and avoid interpreting the result as a benchmark of the entire application.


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

Five tests were implemented:

- `TestUniqueAgentPositions`
- `TestMoveAgentAvoidsOccupiedCells`
- `TestIsOccupied`
- `TestAgentStaysWhenCellOccupied`
- `TestAgentMovesToEmptyCell`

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
