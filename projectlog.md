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
