# 🚀 Engineering Log: Orbital Logistic Planner

**Project:** Orbital Logistic Planner (Studium Generale for CSE)
**Author:** [Lam]
**System:** CachyOS (Arch Linux)
**Language:** Go (Golang)

---

## 📅 Session 1: Project Inception & Setup
**Date:** 2026-01-30

### 1. Topic Selection
* **Initial Idea:** Small Form Factor (SFF) PC Optimization.
* **Pivot:** Switched to **Space Logistics** (Rocket Launch Optimization).
* **Rationale:** Space logistics fits the course requirements better:
    * **Nonlinear Optimization:** The Tsiolkovsky Rocket Equation ($\Delta v$) is 
    inherently logarithmic/nonlinear.
    * **MCDM (Decision Making):** Choosing a launch provider involves conflicting 
    criteria (Cost vs. Reliability vs. Schedule).
    * **Visualization:** Orbital mechanics offer better visual potential for the web app.

### 2. Technology Stack Decision
* **Original Plan:** Python + Streamlit (Standard for Data Science).
* **Final Decision:** **Go (Golang)** + **HTMX**.
* **Why Go?**
    * Learning opportunity (Simplicity, Systems Programming).
    * Single binary deployment (easier for "Teaching Case" verification).
    * Performance and strict typing (similar discipline to Java but less boilerplate).

### 3. Environment Setup (CachyOS)
* **Installation:** Installed Go via Pacman (`sudo pacman -Syu go`).
* **Workspace:** Created project root `~/orbital-logistic-planner`.
* **Version Control:** Initialized Go Module:
    ```bash
    go mod init [github.com/local/orbital-logistic-planner](https://github.com/local/orbital-logistic-planner)
    ```

### 4. Project Structure
Established the Standard Go Project Layout to separate concerns:
* `cmd/server/`: Entry point (`main.go`).
* `pkg/physics/`: Mathematical models (Rocket Equation).
* `pkg/mcdm/`: Decision algorithms (TOPSIS).
* `templates/`: HTML frontend files.
* `static/`: CSS/JS assets.

### 5. "Hello World" Prototype
* **Backend:** Created a basic HTTP server in `cmd/server/main.go` listening on port 8080.
* **Frontend:** Created a simple `templates/index.html` to verify server functionality.
* **Verification:** Ran `go run cmd/server/main.go`. Browser successfully loaded the 
title "Orbital Logistic Planner".

---

## 📝 Next Steps (To-Do)
- [ ] **Physics Engine:** Implement `calculateDeltaV` function in `pkg/physics/rocket.go`.
- [ ] **Data Model:** Create the `Rocket` struct to hold specs (Falcon 9, Electron, etc.).
- [ ] **API Endpoint:** Connect the frontend form to the Go backend via POST request.
- [ ] **MCDM Logic:** Implement the selection algorithm to rank rockets.

## 📅 Session 2: Physics Engine Implementation
**Date:** 2026-01-30

### 1. Physics Logic (`pkg/physics`)
* Implemented `CalculateAchievedDeltaV` using the Tsiolkovsky Rocket Equation.
* Implemented `RequiredDeltaV` estimating orbital velocity + gravity losses.

### 2. Verification (Unit Testing)
* Created `rocket_test.go` to validate math against known Falcon 9 parameters.
* **Result:** `go test -v ./pkg/physics` passed.
* **Observation:** The math correctly estimates that a single stage provides ~6-7km/s, 
confirming multi-staging is needed for orbit (which is physically accurate).

## 📅 Session 3: MCDM Implementation
**Date:** 2026-01-30

### 1. Decision Logic (`pkg/mcdm`)
* Implemented **TOPSIS** Algorithm (Technique for Order of Preference by Similarity to Ideal Solution).
* Created struct `Rocket` with attributes Cost (Non-beneficial) and Reliability (Beneficial).
* Implemented Vector Normalization and Euclidean Distance calculation.

### 2. Verification
* Created `topsis_test.go`.
* Validated that changing the weights (Cost vs. Reliability) correctly changes the winner.
* **Result:** The Cheap rocket wins when Cost weight is high; the Safe rocket wins 
when Reliability weight is high.

## 📅 Session 4: System Integration & UI Prototyping
**Date:** 2026-01-30

### 1. Backend Integration
* Updated `cmd/server/main.go` to import and utilize the `pkg/physics` and `pkg/mcdm` packages.
* Created the `RocketSpec` struct to serve as the in-memory database of launch vehicles (Falcon 9, Electron, Ariane 6, etc.).
* Implemented the HTTP POST handler (`processCalculation`) to:
    1. Parse user inputs (Payload Mass, Target Orbit).
    2. Filter rockets based on physics capacity (Payload to LEO).
    3. Run TOPSIS to rank the remaining candidates.

### 2. Frontend Implementation
* Built a responsive UI in `templates/index.html` using standard HTML/CSS.
* Integrated **Chart.js** to visualize the TOPSIS results (Bar Chart comparing Fit Score vs. Cost).
* Implemented **HTMX-style interaction** (Server-Side Rendering) where the Go server recalculates data and re-renders the template on form submission.

### 3. Verification
* Tested the "Budget vs. Reliability" slider logic.
* **Observation:** Confirmed that extreme weight values (e.g., 100% Cost) correctly altered the ranking order in the UI.

---

## 📅 Session 5: Advanced Visualization (The "Flair")
**Date:** 2026-01-30

### 1. Orbital Physics Simulation
* Implemented a `Spiral Path` generator in Go to simulate a launch trajectory (Gravity Turn).
* Added a `generateCircle` helper function to create coordinate arrays for Earth, Target Orbits, and Reference Orbits.
* **Math Logic:** Used parametric equations ($x = r \cdot \cos(\theta), y = r \cdot \sin(\theta)$) to generate smooth orbital rings.

### 2. Interactive "Mission Control" Dashboard
* **Tab System:** Split the UI into "Mission Control" (Data/Forms) and "Flight Simulation" (Visuals) tabs.
* **Orbital Radar:** Created a custom Scatter Plot in Chart.js designed to look like a radar screen.
    * **Dynamic Scaling:** Implemented logic in Go (`ViewScale`) to automatically zoom the view based on the target (LEO vs. GEO vs. Lunar).
    * **Context Layers:** Added reference orbits for Sputnik, ISS, GPS, GEO, and the Moon to provide scale context.

### 3. Technical Challenges & Fixes
* **Issue:** The chart was distorted (Earth looked oval) because the canvas was rectangular but the axis scales were square (1:1).
* **Fix:** Implemented an Aspect Ratio calculator in JavaScript.
    * Formula: `xLimit = yLimit * (containerWidth / containerHeight)`.
    * Result: The X-axis automatically expands to fill the rectangle while maintaining a perfect 1:1 pixel ratio for physics accuracy.
* **Issue:** Chart collapsed/hidden when inside a hidden Tab.
* **Fix:** Added a visibility check in the Tab Switcher logic to force a chart redraw/resize event when the user clicks the "Flight Simulation" tab.

### 4. Final Polish
* Added **chartjs-plugin-zoom** to enable Pan (Drag) and Zoom (Scroll) interactivity.
* Styled the dashboard with a "Dark Mode" aesthetic (Slate/Blue/Red color palette) to mimic professional aerospace software.

---

## 📝 Next Steps (To-Do)
- [ ] **Interplanetary Expansion:** Upgrade physics to calculate Hohmann Transfers to Mars/Venus.
- [ ] **Crewed Missions:** Add constraints for G-Force and Life Support mass.
- [ ] **Round Trips:** Implement the Rocket Equation for return journeys (fuel for fuel).
