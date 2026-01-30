# Project Blueprint: The Orbital Logistics Planner (Go Edition)

## 1. Project Overview
**Course:** Studium Generale (Business Decision Making for CS)
**Project Title:** The Orbital Logistics Planner
**Goal:** A web application that combines **Nonlinear Physics Optimization** (Rocket Equation) with **Multi-Criteria Decision Making (MCDM)** to solve a complex logistics problem: delivering a payload to space.

---

## 2. Problem Formulation (The "Teaching Case")

### Scenario
A "Client" needs to launch a payload to a specific orbit with conflicting constraints (Budget vs. Time vs. Reliability).

### Mathematical Models

#### A. Nonlinear Optimization (The Physics)
* **Goal:** Minimize Fuel Mass / Maximize Payload Efficiency.
* **Key Algorithm:** Tsiolkovsky Rocket Equation.
    * Formula: $\Delta v = I_{sp} \cdot g_0 \cdot \ln \left( \frac{m_{initial}}{m_{final}} \right)$
* **Key Algorithm:** Hohmann Transfer Orbit.
    * Formula: Calculates the $\Delta v$ required to move between two circular orbits (e.g., LEO to GEO).

#### B. MCDM Problem (The Business Decision)
* **Goal:** Select the optimal Launch Vehicle (Rocket) from a list of alternatives.
* **Method:** **TOPSIS** (Technique for Order of Preference by Similarity to Ideal Solution) or **AHP** (Weighted Scoring).
* **Alternatives:** Falcon 9, Electron, Ariane 6, Vulcan Centaur, Saturn V (Reference).
* **Criteria:**
    1.  **Cost per kg** (Minimize)
    2.  **Reliability** (Maximize)
    3.  **Availability/Wait Time** (Minimize)
    4.  **Orbit Precision** (Maximize)

---

## 3. Technical Implementation (The Go Stack)

### Tech Stack
* **Backend:** **Go (Golang)** 1.21+
    * *Core Library:* `net/http` (Standard library web server).
    * *Data:* `encoding/csv` and `encoding/json`.
* **Frontend:** HTML5 + CSS (Simple clean UI).
* **Interactivity:** **HTMX**.
    * *Why:* Allows the Go server to update parts of the HTML page dynamically without writing complex JavaScript.
* **Visualization:** **Chart.js** (via CDN).
    * *Why:* Standard library for rendering bar charts and scatter plots in the browser.

### Application Architecture
1.  **The Server (`main.go`):**
    * Serves static files (HTML/CSS).
    * API Endpoint: `POST /calculate` receives payload/orbit data.
2.  **The Physics Package (`pkg/physics`):**
    * Go `structs` representing Orbits and Missions.
    * Functions to calculate Delta-V (The "Nonlinear" part).
3.  **The Decision Package (`pkg/mcdm`):**
    * Go `structs` representing Rockets.
    * Implementation of the TOPSIS algorithm to sort the `[]Rocket` slice.
4.  **The View (`templates/index.html`):**
    * A single HTML file containing the Form and the Chart containers.

---

## 4. Required Data Structure (The "Database")

The application will use a `rockets.json` or `rockets.csv` file (or hardcoded Go slice) with this schema:

```go
type Rocket struct {
    Name            string  `json:"name"`
    Manufacturer    string  `json:"manufacturer"`
    LEOCapacityKg   float64 `json:"leo_capacity_kg"`
    CostPerLaunch   float64 `json:"cost_per_launch_usd"`
    SuccessRate     float64 `json:"success_rate_percent"` // e.g. 0.98
    AvailabilityMo  int     `json:"availability_months"`
    IspVacuum       float64 `json:"isp_vacuum"`           // Specific Impulse
}
