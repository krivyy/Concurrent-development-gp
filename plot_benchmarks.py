#!/usr/bin/env python3
"""Plot measured simulation-step timings from the benchmark CSV."""

import argparse
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import pandas as pd


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("csv", nargs="?", default="benchmark_results.csv", help="benchmark CSV path")
    parser.add_argument("--output-dir", default="benchmark_plots", help="directory for PNG graphs")
    args = parser.parse_args()

    data = pd.read_csv(args.csv)
    required = {"input_size", "implementation", "threads", "iteration", "steps", "execution_time_ms"}
    missing = required - set(data.columns)
    if missing:
        parser.error("CSV is missing columns: " + ", ".join(sorted(missing)))
    if data.empty or not {"serial", "parallel"}.issubset(set(data["implementation"])):
        parser.error("CSV must contain serial and parallel measurements")
    if data["steps"].nunique() != 1:
        parser.error("CSV contains different step counts; compare one benchmark run at a time")

    steps = int(data["steps"].iloc[0])
    averages = (data.groupby(["input_size", "implementation", "threads"], as_index=False)
                ["execution_time_ms"].mean())
    averages["ms_per_step"] = averages["execution_time_ms"] / steps
    out = Path(args.output_dir)
    out.mkdir(parents=True, exist_ok=True)

    fig, ax = plt.subplots(figsize=(9, 6), layout="constrained")
    serial = averages[averages["implementation"] == "serial"].sort_values("input_size")
    ax.plot(serial["input_size"], serial["ms_per_step"], "o-", label="Serial (1 thread)")
    parallel = averages[averages["implementation"] == "parallel"]
    for workers, group in parallel.groupby("threads", sort=True):
        group = group.sort_values("input_size")
        ax.plot(group["input_size"], group["ms_per_step"], "o-", label=f"Parallel ({workers} workers)")
    ax.set(title="Serial and parallel simulation performance", xlabel="Population size (agents)",
           ylabel="Average execution time (ms per step)")
    ax.grid(True, alpha=0.25)
    ax.legend()
    fig.savefig(out / "serial_vs_parallel.png", dpi=300)
    plt.close(fig)

    fig, ax = plt.subplots(figsize=(9, 6), layout="constrained")
    for size, group in parallel.groupby("input_size", sort=True):
        group = group.sort_values("threads")
        ax.plot(group["threads"], group["ms_per_step"], "o-", label=f"{size:,} agents")
    ax.set(title="Parallel simulation performance by worker count", xlabel="Parallel workers (GOMAXPROCS)",
           ylabel="Average execution time (ms per step)")
    ax.set_xticks(sorted(parallel["threads"].unique()))
    ax.grid(True, alpha=0.25)
    ax.legend(title="Population")
    fig.savefig(out / "parallel_scaling.png", dpi=300)
    plt.close(fig)
    print(f"Saved graphs to {out}")


if __name__ == "__main__":
    main()
