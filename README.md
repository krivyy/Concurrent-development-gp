# Flu Spread Simulation Across Ireland

An agent-based flu simulation built for Concurrent Development. The program models people moving across an Ireland-shaped grid, tracks infections and recovery, and displays the simulation in a browser. It provides serial and parallel implementations so their performance can be compared.

## Project overview and objectives

The project explores how an infectious disease can spread through a population and how the work involved in a simulation can be divided across CPU workers. Each simulated person is an **agent** with a location and health information. The map is a grid shaped like Ireland, and the browser draws a snapshot after each step.

The project has four main goals:

1. Model movement, infection and recovery for a population of individual agents.
2. Add vaccination, asymptomatic infection and quarantine to the model.
3. Implement serial and parallel versions and preserve valid agent positions.
4. Check correctness and compare execution times on different machines.

This is a simplified computing model, not an epidemiological forecast. Its probabilities and movement rules are assumptions chosen for the simulation. The results are useful for studying the implementation and its performance; they should not be used to predict real outbreaks.

## Contents

- [Getting started](#getting-started)
- [Background: agent-based modelling](#background-agent-based-modelling)
- [System architecture](#system-architecture)
- [How the simulation works](#how-the-simulation-works)
- [Serial and parallel implementations](#serial-and-parallel-implementations)
- [Tests and correctness](#tests-and-correctness)
- [Benchmarking and visualisation](#benchmarking-and-visualisation)
- [Benchmark results](#benchmark-results)
- [Limitations and possible further work](#limitations-and-possible-further-work)
- [Project files](#project-files)
- [Questions for a project discussion](#questions-for-a-project-discussion)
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

## Background: agent-based modelling

An agent-based model represents individual members of a population and gives each member a set of rules. Instead of storing only a total number of infected people, this project stores each person's grid position, health state and intervention properties. The overall outbreak develops as those individuals move and interact over repeated steps.

This approach lets the simulation consider **local contact**. A susceptible person is exposed to infected people in nearby cells, not every infected person on the map. Where agents are placed and how they move therefore matter. The simulation also uses random choices, so two runs can follow different paths even when they use the same settings.

The model is related to the SIR model:

- **Susceptible:** a person can catch the disease.
- **Infected:** a person has the disease and can transmit it. This project distinguishes symptomatic and asymptomatic infections.
- **Recovered:** a person has recovered and remains immune for the rest of the run.

Vaccination modifies the chance of catching the disease. Quarantine changes movement. They add behaviour to the basic state progression without introducing separate exclusive health states.

### Why a spatial grid?

The grid gives every person an integer position `(x, y)`. It makes it possible to define nearby contact using adjacent cells and to visualise the population. The Ireland outline is a representation of the land area; it does not include roads, towns, population density or actual travel patterns. Grid cells are abstract locations, and one simulation step has no specified real-world duration.

Restricting each cell to one agent is a project rule that makes placement and movement conflicts explicit. It is not a statement that a real geographical area contains only one person. In the parallel version, enforcing this rule also creates a useful concurrency problem: several workers can propose movement to the same destination.

## System architecture

The application consists of a Go server and a browser interface. The server owns the simulation state; the browser requests a frame and displays what the server returns.

```text
ireland.json ──► Go server: land mask and initial population
                          │
Browser ── request ──► /frame handler ──► serial or parallel step
Browser ◄─ response ── grid cell bytes + statistics
   │
   └── draws the map and updates counters
```

At startup, `main` reads the `-parallel` flag, creates a population with `reset()` and starts the HTTP server. The server reads `ireland.json` from the working directory. When the page requests `/frame?action=next`, the server advances one step; `/frame?action=restart` creates a fresh population. The response body contains one byte per cell, and the `X-Stats` response header contains JSON statistics. JavaScript in `index.html` converts cell codes into colours and updates the on-screen counters.

The HTTP handler locks shared state while processing a request. This prevents two simultaneous requests from updating or resetting the same simulation at once. The parallel implementation also uses its own worker coordination within a step, described below.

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

### From program startup to a displayed frame

The normal execution path is:

1. Go loads the Ireland outline and builds a land mask before `main` begins.
2. `main` reads the command-line flag that selects serial or parallel mode.
3. `reset()` creates the initial population and sets the step counter to zero.
4. The HTTP server listens on `localhost:8080` and serves `index.html`.
5. The browser requests a frame from `/frame`.
6. For a `next` action, the server advances the chosen implementation by one step, then prepares a frame.
7. The browser turns the returned cell codes into pixels and updates the statistics.
8. The browser requests the next step while playback is active.

The `/frame` handler holds a mutex while accessing the shared agents and step counter. That makes each request's state update and frame creation one protected operation. Multiple browser tabs connect to the same server-side simulation, so their requests interact with that shared state.

### Health state and interventions

The model follows a susceptible–infected–recovered progression, with symptomatic and asymptomatic infection as separate states. Vaccination and quarantine are additional Boolean properties rather than separate health states. A vaccinated person can therefore be susceptible, infected or recovered, and an infected person can also be quarantined.

A step uses the health states recorded at its beginning when checking transmission. This prevents someone newly infected during the step from immediately infecting someone else in that same step. An agent who reaches recovery during a step can still be considered infectious for that step because they were infected at its start.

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

### Initial population

When `reset()` runs, it clears the occupancy grid and collects the land cells. `placeAgents()` generates a random permutation of those cells and assigns a different location to each agent. If the population is larger than the number of land cells, placement stops with an error instead of putting two agents in one cell.

The program then randomly selects 25% of the population for vaccination. With the normal population of 100,000, that gives 25,000 vaccinated agents. It gives the first 25 agents in the randomly placed population an infection state and recovery counter. `infectedState()` uses the asymptomatic probability to decide whether each initial infection has symptoms. Initial agents are assigned a 70% quarantine chance regardless of symptom status.

### Movement and spatial contact

A non-quarantined agent chooses `dx` and `dy`, each from `-1`, `0` or `1`. Combining these values gives eight neighbouring directions and an option to stay in the same position. A proposed move must remain inside the grid, be on land and meet the implementation's occupancy rules. An invalid move leaves the agent at their current location.

After movement, the simulation examines the neighbourhood around each susceptible agent. The search loops also visit the person's own cell, but that cell contains the susceptible agent and is not an infected neighbour. Since only one agent can occupy a cell, relevant infectious contacts are in the eight surrounding cells:

```text
 NW   N   NE
  W   P    E       P = susceptible person
 SW   S   SE       Surrounding positions = possible neighbours
```

This is a local contact rule. It does not model households, workplaces, long-distance travel or population movement between cities.

### How infection probability is calculated

For each susceptible person, the program examines the cells immediately around them. For each infected neighbour, it starts with the 30% base chance and applies any relevant reductions:

| Susceptible person | Neighbour | Chance for that exposure in one step |
|---|---|---:|
| Unvaccinated | Symptomatic | 30% |
| Vaccinated | Symptomatic | 30% × 0.20 = 6% |
| Unvaccinated | Asymptomatic | 30% × 0.65 = 19.5% |
| Vaccinated | Asymptomatic | 30% × 0.20 × 0.65 = 3.9% |

These are chances **per infected neighbour**, not a single combined chance for the whole step. The program draws a random number for each exposure it checks. If infection occurs, it records the decision and applies it after checking the population. An infected agent's recovery counter decreases each step. Once it reaches zero, the agent becomes recovered and leaves quarantine if necessary.

### Worked example: vaccination and exposure

Consider a vaccinated susceptible agent next to one symptomatic infected agent. The base transmission chance is `0.30`. Vaccination reduces this by 80%, so the remaining chance is:

```text
0.30 × (1 − 0.80) = 0.06 = 6%
```

If the neighbour is asymptomatic, the program applies another factor of `0.65`:

```text
0.30 × 0.20 × 0.65 = 0.039 = 3.9%
```

The program draws a random number and compares it with the relevant probability. A successful draw records an infection. With several infected neighbours, the agent has multiple exposure opportunities in that step; the table above describes each opportunity, not their combined probability.

### Worked example: quarantine and recovery

Suppose a newly infected symptomatic person is selected for quarantine. Their `InfectedCounter` starts at 75, and they stay in their cell while quarantined. On each simulation step, the counter is reduced. While they remain infected, adjacent susceptible people can still be exposed to them. When the counter reaches zero, the agent becomes recovered and their quarantine flag is cleared.

An asymptomatic person also has a recovery counter. For new infections, their chance of being quarantined is 15%; a symptomatic person's chance is 70%. The lower quarantine chance represents a model assumption that infections without symptoms are less likely to be identified.

### One step in the serial simulation

1. Save each agent's health state at the beginning of the step.
2. Visit agents in order. Non-quarantined agents attempt a random move to an empty land cell; infected agents progress towards recovery.
3. For each susceptible agent, inspect neighbouring cells and record any new infection.
4. Apply the recorded infections, assigning symptom status, a recovery counter and a possible quarantine status.
5. Prepare the cell data and counts for the browser to display.

The land mask and occupancy grid make repeated checks efficient. The land mask is computed from the Ireland outline at startup. The occupancy grid stores zero for an empty cell and an agent index plus one for an occupied cell. A cell at `(x, y)` is stored at `y * GridWidth + x` in the one-dimensional grid.

### Code walkthrough: key data and functions

| Code | Purpose |
|---|---|
| `Agent` | Stores a person's position, health state, vaccination flag, quarantine flag and infection counter. |
| `Point` | Holds a map or grid coordinate. |
| `Frame` | Holds the counts, step number, grid dimensions, mode and worker count sent to the browser. |
| `loadOutline()` | Reads the outline points from `ireland.json`. |
| `buildLandMask()` | Converts the outline into a Boolean grid of land and ocean cells. |
| `isLand()` | Looks up whether a valid grid cell is land. |
| `reset()` | Clears the previous run and creates, vaccinates and infects a fresh population. |
| `placeAgents()` | Randomly assigns unique land positions and fills the serial occupancy grid. |
| `isOccupied()` | Checks the serial occupancy grid for an agent. |
| `moveAgent()` and `tryMoveAgent()` | Choose a random direction, validate the destination and update a valid serial move. |
| `updateAgents()` | Runs a serial simulation step. |
| `infectedState()` | Randomly chooses symptomatic or asymptomatic infection. |
| `makeFrame()` | Builds the cell-code array and population statistics for the browser. |

`buildLandMask()` scans the map row by row. For each row, it finds and sorts the positions where the row crosses the coastline, then marks cells between pairs of crossings as land. This work is performed when the mask is built; movement can then look up a Boolean value rather than test the coastline for every proposed move.

The occupancy grid is also stored as a one-dimensional slice. For a grid width of 443, for example, cell `(3, 2)` maps to index `2 × 443 + 3 = 889`. A zero value means empty. A value of `1` refers to agent index `0`, a value of `2` refers to agent index `1`, and so on. Adding one makes it possible to use zero as the empty-cell marker.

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

### Why the stages need coordination

A goroutine is a unit of work scheduled by Go. The worker pool receives ranges of agents through a channel; workers can process their ranges concurrently. A `WaitGroup` acts as a barrier: the next phase waits until all work in the current phase has finished. The pool is created once and reused instead of starting new workers for every phase.

A potential conflict occurs if two agents propose the same destination. Workers first write proposals to separate entries. The serial resolution phase then examines them in agent order and reserves the destination for at most one agent. Because proposals are checked against occupancy at the **start** of the step, the parallel version does not let an agent propose a cell that was occupied then, even if its occupant moves away during that step.

For example, if Alice leaves a cell and Ben wants to enter it, Ben may be allowed to move there later in the serial loop. In the parallel version, Ben's proposal is rejected because the cell was occupied in the starting snapshot. This is one reason the two implementations can produce different movements.

### Parallel buffers and shared data

The parallel implementation uses a collection of temporary slices called `parallelBuffers`. They hold starting states, the parallel occupancy grid, proposed destinations, movement permissions, reserved destinations and new-infection decisions. A `sync.Pool` allows buffers to be reused between calls. At the start of a step, the required slices are resized and the entries that need clearing are reset.

The parallel occupancy grid is local to the parallel buffers. It is separate from the global `occupied` grid used by the serial implementation. During the initial parallel snapshot, each agent writes its own state entry and its own occupied cell; valid unique positions are therefore an important assumption for the parallel algorithm. After that phase completes, movement proposals read the snapshot. Conflict resolution then updates the parallel occupancy grid before workers check infections.

Per-chunk random generators avoid sharing the same random generator between concurrent tasks. Their seeds are derived from seeds taken from the simulation's main generator. Worker count can change chunk boundaries and random streams, so repeatability should be interpreted for a fixed configuration.

### Why parallel work may not scale perfectly

Not every operation is parallel. The movement-conflict pass examines proposals in order, and the worker pool waits between phases. The program also spends time distributing jobs, clearing and managing buffers, and accessing memory. These costs may become a larger fraction of a step as the parallel parts get faster.

Amdahl's law expresses the limit imposed by a serial portion of a workload. In a simplified example, if 20% of a workload must remain serial and the remaining 80% could be parallelised perfectly, the theoretical speed-up with four workers would be `1 / (0.20 + 0.80 / 4) = 2.5×`. This is an illustration, not a measured serial fraction for this project. Real results also include coordination and memory costs.

### Serial and parallel comparison

| Aspect | Serial | Parallel |
|---|---|---|
| Processing | Agents are visited in order. | Agent ranges are processed by worker goroutines in parallel phases. |
| Movement | Each valid move updates occupancy immediately. | Workers propose moves against the starting snapshot; conflicts are resolved in order. |
| Infection checks | Susceptible agents are processed in a loop. | Workers check separate groups after movement is resolved. |
| Coordination | Ordinary sequential loops. | Channel, worker pool and `WaitGroup`, plus a serial conflict-resolution phase. |
| Random numbers | Uses the simulation's generator. | Uses per-chunk generators seeded from the simulation generator. |

The implementations use different movement rules and random streams. Starting with the same seed does **not** guarantee identical trajectories between serial and parallel modes or across worker counts. Repeatability is checked within each mode with a fixed seed and worker configuration.

## Tests and correctness

Run the tests and the Go race detector from the project folder:

```bash
go test ./... -v
go test -race ./...
```

The tests in [main_test.go](main_test.go) cover unique starting positions, occupancy lookups, movement into empty and occupied cells, and repeated serial and parallel runs with the same seed. The simulation test checks 100,000 agents for valid land positions, unique cells and health-state totals during the exercised steps. The race detector checks for data races in the code exercised by the tests; it does not prove that all possible executions are race-free.

### What the checks verify

The tests cover individual functions and short simulation runs:

| Area | What is checked |
|---|---|
| Initial placement | Agents receive unique positions, and the serial occupancy grid references them correctly. |
| Movement | An agent cannot enter an occupied cell, can move into an empty land cell, and does not leave stale serial occupancy entries. |
| Population integrity | Agents remain on land, occupy unique cells, have valid health states and add up to the expected population. |
| Repeatability | A fixed seed and configuration produce the same result when a serial run is repeated and when a parallel run is repeated. |
| Quarantine and recovery | Quarantined symptomatic and asymptomatic agents remain stationary, progress their recovery counter and leave quarantine on recovery in both modes. |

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

### Benchmark questions

The measurements are intended to answer three questions:

1. How does the time for a serial step compare with a parallel step at the same population size?
2. How does changing the worker count affect the parallel implementation?
3. Do these trends look the same on the two machines that supplied results?

The input size is the number of agents. The grid dimensions remain fixed throughout a benchmark run, so population size changes density as well as the number of agents. A run measures 20 successive steps by default; it does not measure isolated operations on a frozen population.

### Measurement method

A benchmark configuration is a combination of population, implementation and worker count. Each is executed in a separate process because the parallel worker pool is initialised once per process. The runner performs an unmeasured warmup, then creates a fresh population for each measured iteration. The default base seed is 42: measured iteration seeds are 43 through 47, with corresponding seeds used for the compared configurations.

The timer covers the requested sequence of simulation updates. It excludes creation of the initial population and results export. Since the model evolves during those steps, later states and the amount of disease-related work can diverge between modes. The measurements compare the actual implementations, rather than identical per-agent operations or the entire browser application.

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

### Example CSV record

Each row represents one timed iteration. For a parallel configuration, the average and speed-up fields are repeated on its iteration rows; the average is calculated from all iterations in that configuration.

| Column | Meaning |
|---|---|
| `input_size` | Number of agents in the run. |
| `implementation` | `serial` or `parallel`. |
| `threads` | Configured parallel worker count; serial is recorded as one. |
| `iteration` | Number of the measured iteration within that configuration. |
| `steps` | Number of successive simulation updates timed. |
| `seed` | Seed used to initialise that iteration. |
| `execution_time_ms` | Elapsed time in milliseconds for all timed steps in the iteration. |
| `average_execution_time_ms` | Mean elapsed time across measured iterations for the configuration. |
| `absolute_speedup` | Mean serial time divided by mean parallel time for the same population. |
| `relative_speedup` | Mean one-worker parallel time divided by mean parallel time for the same population. |
| `efficiency` | Relative speed-up divided by the worker count, stored as a fraction. |
| `machine`, `go_version`, `os`, `arch`, `logical_cpus` | Context recorded with the measurements. The machine label is user-supplied or defaults to the host name. |

For example, if an iteration of 20 steps takes 60 ms, its time divided by the number of steps is `60 / 20 = 3 ms per step`. The notebook averages the measured iteration times for each configuration and divides by the step count to plot average milliseconds per step.

### Open the notebook

Install Python 3 and the plotting dependencies, then launch JupyterLab:

```bash
python3 -m pip install -r BenchmarkResults/benchmark-requirements.txt
python3 -m jupyterlab
```

On Windows, use `py` in place of `python3` if needed. Open [benchmark_visualisation.ipynb](BenchmarkResults/benchmark_visualisation.ipynb) and run its cells in order. It can also be opened with the Jupyter extension in VS Code.

The notebook is set to the main results: `CSV_PATH` is `isabel_results.csv` and `CPU_NAME` is `Intel Core i9-13900H`. To view another results file, change both in the first code cell (for example `terry_results.csv` and `AMD Ryzen AI 7 350`), and set `OUTPUT_DIR` to a separate folder so the committed graphs are not replaced. To label results measured on the computer running the notebook, use `CPU_NAME = detect_cpu_name()`. Paths are relative to the notebook's working directory. It displays four graphs and saves them as PNG files.

Run the benchmark separately on each machine with matching settings, different machine labels and different output filenames. Record CPU model, power mode and background workload, and close other demanding applications during measurement. Results describe the existing simulation implementations, not the performance of the full browser application.

### Understanding speed-up and efficiency

Suppose a serial run averages 100 ms and a parallel run with four workers averages 40 ms. Its absolute speed-up is `100 / 40 = 2.5×`. If the one-worker parallel run averages 120 ms, its relative speed-up is `120 / 40 = 3×`, and its relative efficiency is `3 / 4 = 0.75`, or 75%.

Absolute speed-up compares the parallel implementation with serial. Relative speed-up compares parallel execution at different worker counts. Efficiency indicates how the relative speed-up compares with the worker count. A worker count of 16 does not imply sixteen physical cores: `GOMAXPROCS` limits simultaneous execution of Go code, and logical CPU threads may share a physical core.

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
- **Larger populations gain more.** At 25,000 agents the best speed-up is only 1.22×, which may be partly explained by coordination costs making up a larger share of the work at this population size.
- **Most of the gain comes from the first 8 workers.** At 100,000 agents, efficiency falls from 87% with 2 workers to 37% with 8 and 15% with 20, and 20 workers was slightly slower than 16. Part of every step still runs on one core (resolving moves), and every phase waits for its slowest chunk before the next one starts (Amdahl's law).
- **The CPU mixes fast and slow cores.** The worker pool divides agents into similarly sized chunks. Differences in core performance and scheduling could contribute to uneven completion times, but these timings alone do not measure where workers ran or establish that as the cause. Smaller tasks could be investigated as a way to improve load balancing, with additional coordination overhead.
- **Parallel with 1 worker is slower than serial** up to 100,000 agents (0.75× to 0.94×), which may reflect the cost of coordinating its phases and worker pool, alongside differences between the implementations.
- **Most runs were consistent:** for most settings the five runs were within about 5% of one another, but a few varied by up to about 29%, so small differences between neighbouring worker counts should not be over-read.

These results cover the first 20 steps of an outbreak. The serial and parallel versions can follow different trajectories, and the benchmark grid differs from the application's grid. Longer runs are useful further work.

### Visualisation of the Intel results

These graphs are generated from Isabel's measurements. Times are averages per simulation step; lower times are better. The speed-up and efficiency graphs use the benchmark definitions above.

#### Serial and parallel execution time

Each line shows how average step time changes with population size. Compare a parallel worker-count line with the serial line at the same population to see the absolute time difference.

![Graph comparing serial and parallel execution time across population sizes](BenchmarkResults/benchmark_plots/serial_vs_parallel.png)

#### Parallel execution time by worker count

Each line represents a population size. This graph shows how adding workers changed the measured time for that workload; the curve is not guaranteed to decrease at every worker count.

![Graph showing parallel execution time by worker count](BenchmarkResults/benchmark_plots/parallel_scaling.png)

#### Absolute and relative speed-up

The left plot compares parallel time with the serial time. The right plot compares each parallel run with the one-worker parallel baseline. The dashed line represents ideal linear speed-up, where doubling workers halves the baseline time.

![Graphs showing absolute and relative parallel speed-up](BenchmarkResults/benchmark_plots/speedup.png)

#### Parallel efficiency

Efficiency divides relative speed-up by the number of workers. The dashed 100% line represents ideal linear scaling relative to the one-worker parallel baseline.

![Graph showing parallel efficiency by worker count](BenchmarkResults/benchmark_plots/efficiency.png)

### Interpreting the Intel graphs and tables

At 100,000 agents, the Intel serial result is 8.95 ms per step and the 16-worker parallel result is 3.07 ms per step. Dividing the serial time by the parallel time gives approximately `8.95 / 3.07 = 2.92×`; the table reports 2.91× using the underlying unrounded averages. This illustrates why calculations made from rounded table entries can differ slightly from the CSV.

The 100,000-agent result also shows that more workers are not automatically better: the measured average is 3.07 ms at 16 workers and 3.24 ms at 20 workers. The difference is relatively small and the runs have variability, so it should not be treated as a general ranking without additional measurements.

At 25,000 agents, the best recorded absolute speed-up is 1.22×. At 200,000 agents it is 3.70×. The larger workload provides more work to distribute, but the measurements alone do not quantify how much of the difference comes from coordination, density, scheduling or other factors.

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

**Comparing the two machines:** the AMD laptop has fewer threads but scaled better, reaching 4.47× at 100,000 agents against 2.91× on the Intel laptop, and its speed-up kept rising up to 16 workers. The measurements show that thread count alone does not determine speed-up. Core characteristics, scheduling, workload distribution and the different Go versions are possible influences, but these runs do not isolate their individual effects.

### Reading the two-machine comparison carefully

The AMD and Intel measurements use the same population sizes, step count and five-iteration approach, but they come from different laptops and different Go patch versions. Their processor designs, operating environments, power settings and background load can affect results. A ratio such as speed-up is calculated against a baseline on the **same machine**; it measures scaling relative to that baseline and does not by itself establish which laptop is fastest in absolute time.

To compare machines, inspect both the absolute milliseconds per step and the speed-up tables. A machine may have a larger speed-up because its serial baseline is slower, even if its parallel time is not the lowest. More repeated runs under recorded conditions would strengthen any explanation of the observed differences.

## Limitations and possible further work

- **Model realism:** the grid, movement and probabilities simplify real geography and disease transmission. Quarantined people can still infect adjacent agents, and recovered people remain immune.
- **Different algorithms:** the serial and parallel movement policies and random streams differ, so performance is not measured on identical trajectories. A future comparison could implement matching policies and verify equivalent outcomes before measuring.
- **Short benchmark window:** 20 steps measure the early part of a run; longer runs could reveal different workloads as infection and recovery change.
- **Measurement variability:** background work, power settings, OS scheduling, hardware and Go versions can influence timings. Repeat runs and preserve machine details when comparing results.
- **Test coverage:** longer simulations, additional worker counts, vaccination and immunity, and direct inspection of the parallel occupancy buffer could be tested further.
- **Scaling:** the serial movement-conflict stage and barriers between phases limit potential speed-up. Smaller tasks or alternative movement strategies could be explored and benchmarked.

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

## Questions for a project discussion

**Why save old health states?** Saving a snapshot gives infection checks a consistent view of who was infected at the start of the step. It prevents a newly infected person from causing a chain of infections within that same step.

**Why does the program have an occupancy grid?** It provides a direct lookup for who occupies a cell. Serial movement updates it as agents move, and infection detection uses it to find nearby people without comparing every healthy agent against the entire population.

**Why does the parallel version resolve proposed moves separately?** Two agents may choose the same empty destination at the same time. Processing their proposals in a controlled order lets the program accept at most one move to that cell.

**What does the mutex protect?** The mutex in the HTTP handler prevents simultaneous requests from advancing or resetting the shared server-side simulation at the same time. Workers within a parallel step use their phase structure and `WaitGroup` for their own coordination.

**Why might 20 workers be slower than 16?** Extra workers can add coordination and scheduling overhead, and the machine may have fewer physical cores than logical threads. Serial work and memory access can also limit gains. The recorded timings show the outcome for the tested run; they do not prove which factor caused it.

**Does the race detector prove the whole program is correct?** No. It can detect data races in code exercised by a test run. Tests also check selected rules and invariants, but additional cases and configurations may reveal other problems.

**Do matching seeds guarantee identical serial and parallel results?** No. The two versions handle movement and random numbers differently. The repeatability checks compare repeated runs within each mode at a fixed configuration.

## Contributors

- **Shadrach Oboh** (`SO`): built the original grid-based SIR simulation and browser visualisation; added the Australia map prototype, vaccination, quarantine and asymptomatic infections; and implemented the benchmark runner, CSV export and visualisation notebook.
- **Isabel Rafter** (`isabel-agent-testing`, `isabel-final-verification`): added unique starting positions, collision prevention and automated tests, extended serial occupancy validation and recovery testing for both implementations, and independently verified the benchmarking framework.
- **Adam** (`AD-grid-improvement`, `AD-parallel-simulation`): worked on an early grid improvement to display a more realistic population representation, and an early parallel version. Made small update to index in parallel branch.
- **Terry** (`TH`, `terry-ireland-serial`): wrote an early sequential version, introduced the Ireland map, increased the grid and population, optimised the serial version and improved parallel performance.

## Licence

[GNU General Public License v3](LICENSE).
