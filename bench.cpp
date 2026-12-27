#include <benchmark/benchmark.h>
#include "race.h"

static void BM_Race(benchmark::State& state, Result (*run)(int, int)) {
    for (auto _ : state) {
        Result res = run(state.range(0), 1000);
        benchmark::DoNotOptimize(res.track.data());
    }
}

int main(int argc, char** argv) {
    for (const auto& p : primitives) {
        benchmark::RegisterBenchmark(p.name, BM_Race, p.run)
            ->Arg(2)->Arg(4)->Arg(8)
            ->UseRealTime()
            ->Unit(benchmark::kMillisecond);
    }
    benchmark::Initialize(&argc, argv);
    benchmark::RunSpecifiedBenchmarks();
}
