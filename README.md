# Concurrent Development - Flu Simulation on a Grid (SIR Model)

**Author:** Shadrach Oboh (`SO` Branch)  
**License:** GNU General Public License v3  

## Description
This is an agent-based simulation modeling the spread of the flu on a 2D discrete grid using the SIR model:
* **Normal (Green):** Healthy, susceptible individuals.
* **Infected (Red):** Contagious individuals who can pass the flu to nearby people on the grid.
* **Recovered (Blue):** Individuals who have recovered and gained immunity.

## How to Run
```bash
go run main.go
```
Open [http://localhost:8080](http://localhost:8080) in your web browser to view the graphic simulation.
