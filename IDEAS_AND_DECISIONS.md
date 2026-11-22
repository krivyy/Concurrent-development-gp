
# Project Ideas and Design Decisions

**Project:** Concurrent Development – Flu Simulation Across Australia

## Purpose

This document records ideas, observations, technical questions and proposed improvements identified during development.

All team members are encouraged to contribute.

The aim is to document our reasoning, consider alternative approaches and record decisions before making significant changes.

Ideas do not have to be implemented to be recorded here.

---

## Ideas and Observations

### 22 November 2026 – Visual Distinction Between Agent States

**Contributed by:** Isabel Rafter

**Observation:**
Vaccinated and recovered agents are displayed using similar shades of blue, making them difficult to distinguish.

**Proposed improvement:**
Consider using more contrasting colours for the different agent states, blue and teal are confusing.

**Reasoning:**
This would make the simulation easier to interpret and improve the clarity of the visualisation.

**Status:** Proposed – awaiting team discussion.

---

### 22 November 2026 – Collision Prevention in Concurrent Movement

**Contributed by:** Isabel Rafter

**Observation:**
During testing, I identified that agents could move into occupied cells. Collision prevention has now been implemented in the sequential movement logic.

**Question:**
How should we prevent collisions when multiple goroutines attempt to move agents simultaneously?

**Possible approaches:**
- Use a mutex to protect shared movement data.
- Calculate proposed movements separately and validate them before updating agent positions.

**Reasoning:**
Concurrent updates could introduce race conditions or inconsistent agent positions. We need to balance correctness with parallel performance.

**Status:** Proposed – further investigation required.

---

## Template for New Ideas

### Date – Idea Title

**Contributed by:**

**Observation or problem:**

**Proposed improvement:**

**Reasoning:**

**Alternative approaches (if applicable):**

**Status:** Proposed / Discussed / Investigating / Implemented / Deferred

**Decision and rationale (when agreed):**

---


### 22 November 2026 – Spatial Resolution and Realism

**Contributed by:** Isabel Rafter

**Observation or problem:**

The simulation uses a 48 × 36 grid to represent Australia. Considering the size of Australia's landmass, each cell represents a substantial geographical area. Restricting occupancy to one agent per cell is therefore unrealistic, as many people would occupy an area of this size in reality.

**Proposed improvement:**

- Increase the number of grid cells to represent smaller geographical areas.
- Consider using a smaller country or island.
- Alternatively, investigate allowing multiple agents to occupy the same cell.

**Reasoning:**

A more appropriate geographical scale could improve the realism of population movement and disease transmission. The current model may oversimplify how people interact across such a large area.

**Alternative approaches (if applicable):**

Increasing grid resolution may require adjustments to population size and movement rules. Allowing multiple agents per cell would require changes to collision detection and infection transmission.

These alternatives could also be investigated to determine their impact on computational performance and parallel speed-up.

**Status:** Proposed – for team discussion.

**Decision and rationale (when agreed):**

To be completed following team discussion.
