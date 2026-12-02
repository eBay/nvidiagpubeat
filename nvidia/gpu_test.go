//******************************************************************
//Copyright 2018 eBay Inc.
//Architect/Developer: Deepak Vasthimal

//Licensed under the Apache License, Version 2.0 (the "License");
//you may not use this file except in compliance with the License.
//You may obtain a copy of the License at

// https://www.apache.org/licenses/LICENSE-2.0

//Unless required by applicable law or agreed to in writing, software
//distributed under the License is distributed on an "AS IS" BASIS,
//WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//See the License for the specific language governing permissions and
//limitations under the License.
//******************************************************************

package nvidia

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func Test_Command_TestEnv(t *testing.T) {
	util := newUtilization()
	cmd := util.command("test", "myquery")

	if len(cmd.Args) != 1 {
		t.Errorf("Expected %d, Actual %d", 1, len(cmd.Args))
	}

	if cmd.Args[0] != "localnvidiasmi" {
		t.Errorf("Expected %s, Actual %s", "localnvidiasmi", cmd.Args[0])
	}
}

func Test_Command_ProdEnv(t *testing.T) {
	util := newUtilization()
	cmd := util.command("prod", "myquery")

	if len(cmd.Args) != 3 {
		t.Errorf("Expected %d, Actual %d", 3, len(cmd.Args))
	}

	if cmd.Args[0] != "nvidia-smi" {
		t.Errorf("Expected %s, Actual %s", "nvidia-smi", cmd.Args[0])
	}

	if cmd.Args[1] != "--query-gpu=myquery" {
		t.Errorf("Expected %s, Actual %s", "--query-gpu=myquery", cmd.Args[1])
	}

	if cmd.Args[2] != "--format=csv" {
		t.Errorf("Expected %s, Actual %s", "--format=csv", cmd.Args[2])
	}
}

func Test_Run_TestEnv(t *testing.T) {
	util := newUtilization()
	query := "utilization.gpu,utilization.memory,memory.total,memory.free,memory.used,temperature.gpu,pstate"
	cmd := util.command("test", query)
	os.Setenv("PATH", ".")
	output, _ := util.run(cmd, 4, query, NewLocal())
	if output == nil {
		//TODO fix unit test case
		//t.Errorf("output cannot be nil")
	}
}

func Test_Run_ProdEnv(t *testing.T) {
	util := newUtilization()
	query := "utilization.gpu,utilization.memory,memory.total,memory.free,memory.used,temperature.gpu,pstate"
	cmd := util.command("prod", query)
	t.Logf("Command: %s", cmd.Path)
	output, _ := util.run(cmd, 4, query, MockLocal{})

	for _, o := range output {
		if o == nil {
			t.Errorf("output cannot be nil.")
		}
	}
}

func Test_Event_Contains_Type_Field(t *testing.T) {
	util := newUtilization()
	query := "utilization.gpu,utilization.memory,memory.total,memory.free,memory.used,temperature.gpu,pstate"
	cmd := util.command("prod", query)
	t.Logf("Command: %s", cmd.Path)

	output, _ := util.run(cmd, 4, query, MockLocal{})
	t.Logf("Nr. of Events: %d", len(output))

	for _, o := range output {
		if o["type"] != "nvidiagpubeat" {
			t.Errorf("event does not contain 'type' field equal to 'nvidiagpubeat'")
		}
	}
}

type computeAppsCSV string

func (csv computeAppsCSV) start(_ *exec.Cmd) *bufio.Reader {
	return bufio.NewReader(strings.NewReader(string(csv)))
}

func TestComputeProcessesCanOutnumberGPUs(t *testing.T) {
	const query = "--query-compute-apps=gpu_uuid,pid"
	const output computeAppsCSV = `gpu_uuid, pid
GPU-a, 240930
GPU-b, 65808
GPU-c, 267414
GPU-d, 222414
GPU-a, 240931
`
	util := newUtilization()
	events, err := util.run(util.command("production", query), 4, query, output)
	if err != nil {
		t.Fatal(err)
	}
	wantPIDs := []float64{240930, 65808, 267414, 222414, 240931}
	if len(events) != len(wantPIDs) {
		t.Fatalf("got %d events for %d processes", len(events), len(wantPIDs))
	}
	for i, pid := range wantPIDs {
		if events[i]["pid"] != pid {
			t.Errorf("event %d: got pid %v, want %v", i, events[i]["pid"], pid)
		}
	}
	if events[0]["gpu_uuid"] != "GPU-a" || events[4]["gpu_uuid"] != "GPU-a" {
		t.Errorf("processes on GPU-a reported UUIDs %v and %v", events[0]["gpu_uuid"], events[4]["gpu_uuid"])
	}
}
