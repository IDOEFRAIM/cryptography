package main

import (
	"encoding/csv"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/sp301415/tfhe-go/tfhe"
)

const (
	NumSamples = 20
	WarmupPBS  = 10
)

var (
	pbsCounts = []int{1, 5, 10, 20, 50}
	threadCounts = []int{1, 2, 4, 8}
	lweDims = []int{500, 630, 742, 830, 900}
	glweRanks = []int{1, 2, 3}
	polyDegrees = []int{512, 1024, 2048, 4096}
)

func main() {
	oldGC := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(oldGC)

	f, err := os.Create("dataset_pbs.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	err = w.Write([]string{
		"sample",
		"lwe_dim",
		"glwe_rank",
		"poly_degree",
		"pbs_per_sample",
		"gomaxprocs",
		"latency_ns",
		"avg_latency_ns",
		"throughput_pbs_s",
		"bytes_allocated",
		"mallocs",
		"num_gc",
		"num_cpu",
		"go_version",
	})
	if err != nil {
		log.Fatal(err)
	}

	sampleID := 0

	for _, lwe := range lweDims {
		for _, glwe := range glweRanks {
			for _, poly := range polyDegrees {

				// REMPLACER CE BLOC PAR LA CONSTRUCTION
				// DE PARAMETERSLITERAL COMPATIBLE AVEC TA VERSION.
				_ = lwe
				_ = glwe
				_ = poly

				params := tfhe.ParamsBinary.Compile()

				for _, threads := range threadCounts {
					if threads > runtime.NumCPU() {
						continue
					}

					runtime.GOMAXPROCS(threads)

					enc := tfhe.NewBinaryEncryptor(params)
					evalKey := enc.GenEvaluationKey()
					eval := tfhe.NewEvaluator(params, evalKey)

					ct := enc.EncryptLWEBool(true)

					for i := 0; i < WarmupPBS; i++ {
						ct = eval.BootstrapFunc(ct, func(x int) int {
							return x
						})
					}

					for _, pbsPerSample := range pbsCounts {
						for sample := 0; sample < NumSamples; sample++ {
							runtime.GC()

							var before runtime.MemStats
							runtime.ReadMemStats(&before)

							start := time.Now()

							for i := 0; i < pbsPerSample; i++ {
								ct = eval.BootstrapFunc(ct, func(x int) int {
									return x
								})
							}

							elapsed := time.Since(start)

							var after runtime.MemStats
							runtime.ReadMemStats(&after)

							totalNs := uint64(elapsed.Nanoseconds())
							avgNs := totalNs / uint64(pbsPerSample)

							throughput := uint64(
								float64(pbsPerSample) / elapsed.Seconds(),
							)

							bytesAllocated :=
								after.TotalAlloc - before.TotalAlloc

							mallocs :=
								after.Mallocs - before.Mallocs

							numGC :=
								uint64(after.NumGC - before.NumGC)

							err = w.Write([]string{
								strconv.Itoa(sampleID),
								strconv.Itoa(lwe),
								strconv.Itoa(glwe),
								strconv.Itoa(poly),
								strconv.Itoa(pbsPerSample),
								strconv.Itoa(threads),
								strconv.FormatUint(totalNs, 10),
								strconv.FormatUint(avgNs, 10),
								strconv.FormatUint(throughput, 10),
								strconv.FormatUint(bytesAllocated, 10),
								strconv.FormatUint(mallocs, 10),
								strconv.FormatUint(numGC, 10),
								strconv.Itoa(runtime.NumCPU()),
								runtime.Version(),
							})
							if err != nil {
								log.Fatal(err)
							}

							sampleID++
						}

						w.Flush()
					}
				}
			}
		}
	}

	log.Println("dataset_pbs.csv generated")
}