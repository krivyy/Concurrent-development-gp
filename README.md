# Concurrent Development - Flu Simulation Across Australia

**Author:** Shadrach Oboh (`SO` Branch)  
**License:** GNU General Public License v3  

## Description
This agent-based flu simulation places a population on a grid constrained to a simplified outline of Australia. People move locally and can transmit flu to nearby people.

The model includes:
* **Susceptible (Green):** Not infected and not vaccinated.
* **Vaccinated (Teal):** Vaccination lowers the chance of catching flu.
* **Symptomatic (Red):** Contagious people with symptoms.
* **Asymptomatic (Amber):** Contagious people without symptoms; they transmit at a lower rate.
* **Recovered (Blue):** People who have recovered and are immune.
* **Quarantine (Dashed ring):** Some infected people are quarantined and remain in place until recovery.

Vaccination starts at 25% of the population. About 30% of infections are asymptomatic. Quarantine is more likely for symptomatic cases than asymptomatic cases. The live counters show vaccination and quarantine totals alongside health states.

## How to Run
```bash
go run main.go
```
Open [http://localhost:8080](http://localhost:8080) in your web browser to view the graphic simulation.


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


