# Concurrent Development - Flu Simulation Across Ireland

**License:** GNU General Public License v3  

## Contributors
* **Shadrach Oboh** (`SO` branch): built the original grid-based SIR simulation and browser visualization, then added the Australia map prototype, vaccination, quarantine, and asymptomatic infections.
* **Isabel Rafter** (`isabel-agent-testing` branch): unique starting positions, collision prevention and automated tests.
* **Adam** (`AD-grid-improvement` branch): grid improvements and the parallel version.
* **Terry**: switched the map to Ireland, increased the grid and population, and optimised the serial version.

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

**Result:** All five tests passed.

### Software Engineering Concepts

The work involved:
- Unit testing
- Test-Driven Development (TDD)
- Deterministic testing
- Refactoring
- Separation of concerns

### Further Work

Further testing is needed to verify that agents maintain unique positions throughout complete simulation runs and that the concurrent implementation safely handles simultaneous movement attempts.


## Ireland Map and Serial Optimisation

**Contributor:** Terry

### Changes made
- Replaced the Australia outline with an outline of Ireland, loaded from `ireland.json`.
- Increased the grid size and the population to 100,000 people.
- Worked out which cells are land once at startup (`landMask`), instead of testing the coastline on every move.
- Added an occupancy grid (`occupied`) so checking whether a cell is free is a single lookup instead of a loop over every person.
- Infection now only checks the 8 cells around each healthy person, instead of every sick person.
- The page now asks the server for one step at a time, because sending every step at once was too large at this population size.

### Result
With 1,000 people, 250 steps went from about 1.4 seconds to about 0.02 seconds, with the same behaviour on average.

### Further Work
- The automated tests need updating to match the new grid-based functions.
- The parallel version will be updated once the approach has been agreed.
