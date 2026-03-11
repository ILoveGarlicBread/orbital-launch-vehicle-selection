package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"path/filepath"
	"strconv"

	// ✅ MODULE PATHS
	"github.com/ILoveGarlicBread/OrbitalLaunchVehicleSelection/pkg/mcdm"
	"github.com/ILoveGarlicBread/OrbitalLaunchVehicleSelection/pkg/physics"
)

type RocketSpec struct {
	ID, Name string
	Cost, Reliability, PayloadLEO float64
}

type PageData struct {
	AppName    string
	ShowResult bool
	Payload    float64
	Orbit      float64
	WeightCost float64
	WeightRel  float64
	
	// Visual Scaling
	OrbitTypeLabel string 
	ViewScale      float64 

	Results    []mcdm.Rocket
	BestRocket string

	// Chart Data
	ChartLabels                 []string
	ChartCosts, ChartScores     []float64

	// Visualizer Data
	EarthX, EarthY           []float64
	SpiralX, SpiralY         []float64
	TargetOrbitX, TargetOrbitY []float64
	
	// Reference Orbits
	SputnikX, SputnikY       []float64
	ISSOrbitX, ISSOrbitY     []float64
	GPSOrbitX, GPSOrbitY     []float64
	GeoOrbitX, GeoOrbitY     []float64
	MoonOrbitX, MoonOrbitY   []float64
}

var rocketDatabase = []RocketSpec{
	{"falcon9", "Falcon 9", 67.0, 0.99, 22800},
	{"electron", "Electron", 7.5, 0.90, 300},
	{"ariane6", "Ariane 62", 115.0, 0.95, 10350},
	{"vulcan", "Vulcan", 110.0, 0.98, 27200},
	{"soyuz", "Soyuz-2", 48.0, 0.97, 8200},
	{"sls", "NASA SLS", 2000.0, 1.0, 95000},
}

// Helper to draw circles
func generateCircle(radiusKm float64) ([]float64, []float64) {
	var xs, ys []float64
	steps := 180
	for i := 0; i <= steps; i++  {
		rad := float64(i) * (2 * math.Pi / float64(steps))
		xs = append(xs, radiusKm*math.Cos(rad))
		ys = append(ys, radiusKm*math.Sin(rad))
	}
	return xs, ys
}

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/", handleHome)
	fmt.Println("🚀 Orbital Launch Vehicle Selection online at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	data := PageData{AppName: "Orbital Launch Vehicle Selection", Payload: 500, Orbit: 400, WeightCost: 50, WeightRel: 50}
	if r.Method == http.MethodPost { processCalculation(r, &data) }
	render(w, data)
}

func processCalculation(r *http.Request, data *PageData) {
	// 1. Inputs
	data.Payload, _ = strconv.ParseFloat(r.FormValue("payload"), 64)
	data.Orbit, _ = strconv.ParseFloat(r.FormValue("orbit"), 64)
	data.WeightCost, _ = strconv.ParseFloat(r.FormValue("w_cost"), 64)
	data.WeightRel, _ = strconv.ParseFloat(r.FormValue("w_rel"), 64)

	// 2. SCALE LOGIC
	earthRadius := 6371.0
	if data.Orbit <= 2000 {
		data.OrbitTypeLabel = "Low Earth Orbit (LEO)"
		data.ViewScale = earthRadius + 2500 
	} else if data.Orbit <= 36000 {
		data.OrbitTypeLabel = "Medium/Geo Orbit (MEO/GEO)"
		data.ViewScale = earthRadius + 40000 
	} else {
		data.OrbitTypeLabel = "Cislunar / Deep Space"
		data.ViewScale = 400000 
	}

	// 3. PHYSICS & MCDM
	// ✅ FIX: We must use the physics package here!
	requiredDV := physics.RequiredDeltaV(data.Orbit)
	fmt.Printf("Calc: Orbit=%.0f km, Required dV=%.0f m/s\n", data.Orbit, requiredDV)

	var candidates []mcdm.Rocket
	for _, r := range rocketDatabase {
		if r.PayloadLEO >= data.Payload {
			candidates = append(candidates, mcdm.Rocket{Name: r.Name, Cost: r.Cost, Reliability: r.Reliability})
		}
	}
	ranked := mcdm.RunTOPSIS(candidates, mcdm.Weights{Cost: data.WeightCost/100, Reliability: data.WeightRel/100})
	
	data.ShowResult = true
	data.Results = ranked
	if len(ranked) > 0 { data.BestRocket = ranked[0].Name } else { data.BestRocket = "Mission Impossible" }
	for _, r := range ranked {
		data.ChartLabels = append(data.ChartLabels, r.Name)
		data.ChartCosts = append(data.ChartCosts, r.Cost)
		data.ChartScores = append(data.ChartScores, r.Score)
	}

	// 4. GENERATE VISUALS
	sputnikAlt := 577.0
	issAlt := 408.0
	gpsAlt := 20200.0
	geoAlt := 35786.0
	moonDist := 384400.0

	data.EarthX, data.EarthY = generateCircle(earthRadius)
	data.TargetOrbitX, data.TargetOrbitY = generateCircle(earthRadius + data.Orbit)

	data.SputnikX, data.SputnikY = generateCircle(earthRadius + sputnikAlt)
	data.ISSOrbitX, data.ISSOrbitY = generateCircle(earthRadius + issAlt)
	data.GPSOrbitX, data.GPSOrbitY = generateCircle(earthRadius + gpsAlt)
	data.GeoOrbitX, data.GeoOrbitY = generateCircle(earthRadius + geoAlt)
	data.MoonOrbitX, data.MoonOrbitY = generateCircle(moonDist)

	// Launch Spiral
	steps := 100
	startAngle := math.Pi / 2 
	endAngle := startAngle - (math.Pi * 2.5) 
	
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		currentR := earthRadius + (data.Orbit * math.Sin(t * math.Pi/2))
		
		theta := startAngle - (t * (startAngle - endAngle))
		data.SpiralX = append(data.SpiralX, currentR * math.Cos(theta))
		data.SpiralY = append(data.SpiralY, currentR * math.Sin(theta))
	}
}

func render(w http.ResponseWriter, data PageData) {
	tmpl, err := template.ParseFiles(filepath.Join("templates", "index.html"))
	if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
	tmpl.Execute(w, data)
}
