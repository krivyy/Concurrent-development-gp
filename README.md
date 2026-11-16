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
