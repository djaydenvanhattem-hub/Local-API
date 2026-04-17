package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/mem"
)

func main() {
	for {
		cpuPercent, _ := cpu.Percent(0, false)
		memStat, _ := mem.VirtualMemory()

		data := map[string]interface{}{
			"cpu": cpuPercent[0],
			"memory": memStat.UsedPercent,
		}

		jsonData, _ := json.Marshal(data)

		http.Post("http://localhost:8080/metrics",
			"application/json",
			bytes.NewBuffer(jsonData))

		time.Sleep(2 * time.Second)
	}
}
