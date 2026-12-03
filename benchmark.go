package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Each configuration runs in a fresh process: parallelWorkers is initialized
// once, so changing GOMAXPROCS in the same process would not resize the pool.
type benchmarkConfig struct {
	Size, Workers, Iterations, Steps int
	Seed                             int64
	Mode, Machine                    string
}

type benchmarkResult struct {
	Config    benchmarkConfig
	ElapsedNS []int64
}

func benchmarkCommand(command string, args []string) error {
	// Every benchmark configuration uses the same larger Ireland grid.
	GridWidth, GridHeight = 576, 757
	landMask = buildLandMask()
	occupied = make([]int, GridWidth*GridHeight)
	if command == "benchmark-worker" {
		if len(args) != 1 {
			return errors.New("benchmark-worker expects a configuration")
		}
		var config benchmarkConfig
		if err := json.Unmarshal([]byte(args[0]), &config); err != nil {
			return err
		}
		result, err := benchmarkWorker(config)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(result)
	}

	flags := flag.NewFlagSet("benchmark", flag.ContinueOnError)
	sizesArg := flags.String("sizes", "25000,50000,100000,200000", "comma-separated population sizes")
	threadsArg := flags.String("threads", "", "comma-separated parallel worker counts (default: 1,2,4,8,16 where available)")
	iterations := flags.Int("iterations", 5, "measured iterations per configuration")
	steps := flags.Int("steps", 20, "simulation steps per iteration")
	seed := flags.Int64("seed", 42, "base random seed")
	hostname, _ := os.Hostname()
	machine := flags.String("machine", hostname, "machine label recorded in the CSV")
	output := flags.String("output", filepath.Join("BenchmarkResults", "benchmark_results.csv"), "CSV output path")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	if *iterations < 1 || *steps < 1 {
		return errors.New("iterations and steps must be positive")
	}
	sizes, err := benchmarkInts(*sizesArg)
	if err != nil {
		return fmt.Errorf("sizes: %w", err)
	}
	available := runtime.GOMAXPROCS(0)
	threads := []int{1}
	if *threadsArg == "" {
		for _, n := range []int{2, 4, 8, 16} {
			if n <= available {
				threads = append(threads, n)
			}
		}
		threads = uniqueSorted(threads)
	} else {
		threads, err = benchmarkInts(*threadsArg)
		if err != nil {
			return fmt.Errorf("threads: %w", err)
		}
	}
	landCount := 0
	for _, land := range landMask {
		if land {
			landCount++
		}
	}
	for _, size := range sizes {
		if size > landCount {
			return fmt.Errorf("population %d exceeds %d available land cells", size, landCount)
		}
	}
	for _, n := range threads {
		if n > available {
			return fmt.Errorf("worker count %d exceeds available GOMAXPROCS %d; choose a lower count", n, available)
		}
	}

	executable, err := os.Executable()
	if err != nil {
		return err
	}
	results := make([]benchmarkResult, 0, len(sizes)*(len(threads)+1))
	for _, size := range sizes {
		configs := []benchmarkConfig{{size, 1, *iterations, *steps, *seed, "serial", *machine}}
		for _, workers := range threads {
			configs = append(configs, benchmarkConfig{size, workers, *iterations, *steps, *seed, "parallel", *machine})
		}
		for _, config := range configs {
			fmt.Fprintf(os.Stderr, "Measuring %s: %d agents, %d worker(s)\n", config.Mode, size, config.Workers)
			payload, err := json.Marshal(config)
			if err != nil {
				return err
			}
			cmd := exec.Command(executable, "benchmark-worker", string(payload))
			cmd.Stderr = os.Stderr
			data, err := cmd.Output()
			if err != nil {
				return fmt.Errorf("%s (%d agents, %d workers): %w", config.Mode, size, config.Workers, err)
			}
			var result benchmarkResult
			if err := json.Unmarshal(data, &result); err != nil {
				return fmt.Errorf("invalid worker output: %w", err)
			}
			results = append(results, result)
		}
	}
	if err := writeBenchmarkCSV(*output, results); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Saved %s\n", *output)
	return nil
}

func benchmarkInts(value string) ([]int, error) {
	var values []int
	for _, part := range strings.Split(value, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("expected positive comma-separated integers, got %q", value)
		}
		values = append(values, n)
	}
	return uniqueSorted(values), nil
}

func uniqueSorted(values []int) []int {
	sort.Ints(values)
	result := values[:0]
	for _, n := range values {
		if len(result) == 0 || result[len(result)-1] != n {
			result = append(result, n)
		}
	}
	return result
}

func benchmarkWorker(config benchmarkConfig) (benchmarkResult, error) {
	result := benchmarkResult{Config: config}
	if config.Size < 1 || config.Workers < 1 || config.Iterations < 1 || config.Steps < 1 || (config.Mode != "serial" && config.Mode != "parallel") {
		return result, errors.New("invalid benchmark configuration")
	}
	runtime.GOMAXPROCS(config.Workers)
	land := make([]Point, 0)
	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			if isLand(x, y) {
				land = append(land, Point{float64(x), float64(y)})
			}
		}
	}
	if config.Size > len(land) {
		return result, errors.New("population exceeds available land cells")
	}

	// One unmeasured warmup initializes the worker pool and buffers. Every
	// recorded iteration starts afresh; matching seeds give both modes the
	// same starting population, but their simulation trajectories can differ.
	for iteration := -1; iteration < config.Iterations; iteration++ {
		iterationSeed := config.Seed + int64(iteration+1)
		initialRNG := rand.New(rand.NewSource(iterationSeed))
		population := make([]Agent, config.Size)
		clear(occupied)
		placeAgents(population, land, initialRNG)
		vaccinated := int(math.Round(float64(config.Size) * VaccinationRate))
		for _, i := range initialRNG.Perm(config.Size)[:vaccinated] {
			population[i].Vaccinated = true
		}
		// Use the application's initial number of infections, capped by size.
		for i := 0; i < InitialInfected && i < config.Size; i++ {
			population[i].State = infectedState(initialRNG)
			population[i].InfectedCounter = RecoverySteps
			population[i].Quarantined = initialRNG.Float64() < 0.70
		}
		stepRNG := rand.New(rand.NewSource(iterationSeed + 1000000000))
		start := time.Now()
		for step := 0; step < config.Steps; step++ {
			if config.Mode == "parallel" {
				updateAgentsParallel(population, stepRNG)
			} else {
				updateAgents(population, stepRNG)
			}
		}
		if iteration >= 0 {
			result.ElapsedNS = append(result.ElapsedNS, time.Since(start).Nanoseconds())
		}
	}
	return result, nil
}

func writeBenchmarkCSV(path string, results []benchmarkResult) (err error) {
	// Write beside the destination and rename only after successful completion.
	file, err := os.CreateTemp(filepath.Dir(path), ".benchmark-*.csv")
	if err != nil {
		return err
	}
	temp := file.Name()
	defer os.Remove(temp)
	writer := csv.NewWriter(file)
	if err = writer.Write([]string{"input_size", "implementation", "threads", "iteration", "steps", "seed", "execution_time_ms", "average_execution_time_ms", "absolute_speedup", "relative_speedup", "efficiency", "machine", "go_version", "os", "arch", "logical_cpus"}); err != nil {
		file.Close()
		return err
	}
	serialTimes := make(map[int]float64)
	oneWorkerTimes := make(map[int]float64)
	for _, result := range results {
		var sum float64
		for _, ns := range result.ElapsedNS {
			sum += float64(ns)
		}
		average := sum / float64(len(result.ElapsedNS))
		if result.Config.Mode == "serial" {
			serialTimes[result.Config.Size] = average
		}
		if result.Config.Mode == "parallel" && result.Config.Workers == 1 {
			oneWorkerTimes[result.Config.Size] = average
		}
	}
	for _, result := range results {
		var sum float64
		for _, ns := range result.ElapsedNS {
			sum += float64(ns) / 1e6
		}
		average := sum / float64(len(result.ElapsedNS))
		for i, ns := range result.ElapsedNS {
			c := result.Config
			row := []string{strconv.Itoa(c.Size), c.Mode, strconv.Itoa(c.Workers), strconv.Itoa(i + 1), strconv.Itoa(c.Steps), strconv.FormatInt(c.Seed+int64(i+1), 10), strconv.FormatFloat(float64(ns)/1e6, 'f', 6, 64), strconv.FormatFloat(average, 'f', 6, 64)}
			if c.Mode == "parallel" {
				avgNS := average * 1e6
				absolute := serialTimes[c.Size] / avgNS
				relative, efficiency := "", ""
				if base, ok := oneWorkerTimes[c.Size]; ok {
					ratio := base / avgNS
					relative = strconv.FormatFloat(ratio, 'f', 6, 64)
					efficiency = strconv.FormatFloat(ratio/float64(c.Workers), 'f', 6, 64)
				}
				row = append(row, strconv.FormatFloat(absolute, 'f', 6, 64), relative, efficiency)
			} else {
				row = append(row, "", "", "")
			}
			row = append(row, c.Machine, runtime.Version(), runtime.GOOS, runtime.GOARCH, strconv.Itoa(runtime.NumCPU()))
			if err = writer.Write(row); err != nil {
				file.Close()
				return err
			}
		}
	}
	writer.Flush()
	if err = writer.Error(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
