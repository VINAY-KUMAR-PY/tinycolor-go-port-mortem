package differential

import (
	"bufio"
	"os"
	"slices"
	"testing"
)

func TestEndpointKillWaitsForProcessState(t *testing.T) {
	endpoint, err := startEndpoint("test helper", os.Args[0], "-test.run=^TestEndpointHelperProcess$", "--", "--endpoint-helper")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := endpoint.stdin.Write([]byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	if err := endpoint.kill(); err != nil {
		t.Fatal(err)
	}
	if endpoint.cmd.ProcessState == nil || endpoint.cmd.ProcessState.Pid() != endpoint.cmd.Process.Pid {
		t.Fatalf("killed process state = %#v, want waited PID %d", endpoint.cmd.ProcessState, endpoint.cmd.Process.Pid)
	}
}

func TestEndpointHelperProcess(t *testing.T) {
	if !slices.Contains(os.Args, "--endpoint-helper") {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		select {}
	}
}
