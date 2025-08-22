package main

import (
	"context"
	"os"
	"strconv"

	log "github.com/sirupsen/logrus"
)

func main() {
	argsWithoutProg := os.Args[1:]

	memUseBytes := uint64(100000000)
	if len(argsWithoutProg) > 0 {
		memUseParm, err := strconv.ParseUint(argsWithoutProg[0], 10, 32)
		if err != nil {
			log.Errorf("Failed to parse memory simulation parameter %v", err)
		} else {
			memUseBytes = memUseParm
		}
	}
	//log.Infof("Simulating load, allocating %d bytes of memory", memUseBytes)
	memLoad := make([]byte, memUseBytes)
	var i uint64
	for i = 0; i < memUseBytes; i += 1 {
		memLoad[i] = 0
	}

	cpuUseCores := float64(1)
	ctx := context.Background()
	if len(argsWithoutProg) > 1 {
		cpuUseParm, err := strconv.ParseFloat(argsWithoutProg[1], 64)
		//This is tricky shit, because it's not so easy to simulate partial cores using simple loops and timings
		//Actually, it's plain impossible. Luckily this is just some simulated benchmark thing and we can assume integer core counts. YAY
		if err != nil {
			log.Errorf("Failed to parse CPU simulation parameter %v", err)
		} else {
			cpuUseCores = cpuUseParm
		}
	}
	//log.Infof("Simulating load, running %d cores of workload until canceled", cpuUseCores)

	for i = 0; i < uint64(cpuUseCores)-1; i += 1 {
		go func() {
			for {
				select {
				case <-ctx.Done():
					break
				default:
					dummy := 0
					dummy++
				}
			}
		}()
	}
	if cpuUseCores > 0 {
		for {
			select {
			case <-ctx.Done():
				break
			default:
				dummy := 0
				dummy++
			}
		}
	}

}
