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

type stringReaderMock struct{ content string }

func (m stringReaderMock) start(cmd *exec.Cmd) *bufio.Reader {
	return bufio.NewReader(strings.NewReader(m.content))
}

func TestDriverVersion(t *testing.T) {
	util := newUtilization()
	query := "--query-gpu=driver_version,name,count,utilization.gpu"
	for _, version := range []string{"460.32", "460.32.03"} {
		t.Run(version, func(t *testing.T) {
			csv := "driver_version, name, count, utilization.gpu [%]\n" +
				version + ", 3090, 2, 10 %\n"
			events, err := util.run(util.command("prod", query), 1, query, stringReaderMock{csv})
			if err != nil {
				t.Fatal(err)
			}
			event := events[0]
			if got := event["driver_version"]; got != version {
				t.Errorf("driver_version = %#v (%T), want %q", got, got, version)
			}
			if got := event["count"]; got != float64(2) {
				t.Errorf("count = %#v (%T), want float64(2)", got, got)
			}
			if got := event["name"]; got != float64(3090) {
				t.Errorf("numeric GPU name = %#v (%T), want float64(3090)", got, got)
			}
		})
	}
}

func TestDriverVersionOnly(t *testing.T) {
	util := newUtilization()
	query := "--query-gpu=driver_version"
	csv := "driver_version\n460.32.03\n"
	events, err := util.run(util.command("prod", query), 1, query, stringReaderMock{csv})
	if err != nil {
		t.Fatal(err)
	}
	if got := events[0]["driver_version"]; got != "460.32.03" {
		t.Errorf("driver_version = %#v (%T), want 460.32.03 as a string", got, got)
	}
}
