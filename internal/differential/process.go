package differential

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

var errResponseTimeout = errors.New("adapter response timeout")

type processLine struct {
	data []byte
	err  error
}

type endpoint struct {
	name    string
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	lines   chan processLine
	stderr  bytes.Buffer
	mu      sync.Mutex
	once    sync.Once
	wait    sync.Once
	waitErr error
}

func startEndpoint(name, executable string, arguments ...string) (*endpoint, error) {
	command := exec.Command(executable, arguments...)
	stdin, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stdin: %w", name, err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stdout: %w", name, err)
	}
	item := &endpoint{name: name, cmd: command, stdin: stdin, lines: make(chan processLine, 1)}
	command.Stderr = &item.stderr
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
		for scanner.Scan() {
			item.lines <- processLine{data: bytes.Clone(scanner.Bytes())}
		}
		if err := scanner.Err(); err != nil {
			item.lines <- processLine{err: err}
		} else {
			item.lines <- processLine{err: io.EOF}
		}
		close(item.lines)
	}()
	return item, nil
}

func (e *endpoint) roundTrip(ctx context.Context, request []byte) ([]byte, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := e.stdin.Write(append(bytes.Clone(request), '\n')); err != nil {
		return nil, fmt.Errorf("write %s request: %w (stderr: %s)", e.name, err, e.stderr.String())
	}
	select {
	case line, ok := <-e.lines:
		if !ok || line.err != nil {
			if line.err == nil {
				line.err = io.EOF
			}
			return nil, fmt.Errorf("read %s response: %w (stderr: %s)", e.name, line.err, e.stderr.String())
		}
		return line.data, nil
	case <-ctx.Done():
		_ = e.kill()
		return nil, fmt.Errorf("%w from %s after %s", errResponseTimeout, e.name, ctx.Err())
	}
}

func (e *endpoint) kill() error {
	var err error
	e.once.Do(func() {
		_ = e.stdin.Close()
		if e.cmd.Process != nil {
			err = e.cmd.Process.Kill()
		}
	})
	_ = e.waitForExit()
	return err
}

func (e *endpoint) close() error {
	var closeErr error
	e.once.Do(func() {
		closeErr = e.stdin.Close()
	})
	waitErr := e.waitForExit()
	if waitErr != nil {
		return fmt.Errorf("%s exit: %w (stderr: %s)", e.name, waitErr, e.stderr.String())
	}
	return closeErr
}

func (e *endpoint) waitForExit() error {
	e.wait.Do(func() {
		e.waitErr = e.cmd.Wait()
	})
	return e.waitErr
}
