package nlp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
)

// Runner manages the long-running Python NLP subprocess and JSON Lines
// communication with it. All calls are serialized.
type Runner struct {
	pythonPath string
	scriptPath string

	mu     sync.Mutex
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	seq    atomic.Uint64
}

// NewRunner creates a Runner that starts pythonPath with scriptPath on demand.
func NewRunner(pythonPath, scriptPath string) *Runner {
	return &Runner{pythonPath: pythonPath, scriptPath: scriptPath}
}

func (r *Runner) nextID() string {
	return fmt.Sprintf("booklex-%d", r.seq.Add(1))
}

// Analyze sends the file path to the Python process and returns the raw
// analysis data.
func (r *Runner) Analyze(filePath string) (*AnalyzeData, error) {
	id := r.nextID()
	raw, err := r.call(id, AnalyzeRequest{
		ID:       id,
		Type:     requestTypeAnalyzeBook,
		FilePath: filePath,
	})
	if err != nil {
		return nil, err
	}

	var data AnalyzeData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("decode analysis data: %w", err)
	}
	return &data, nil
}

// LookupWord asks the Python process for the dictionary entry of a word.
func (r *Runner) LookupWord(lemma string) (*LookupData, error) {
	id := r.nextID()
	raw, err := r.call(id, LookupRequest{
		ID:    id,
		Type:  requestTypeLookupWord,
		Lemma: lemma,
	})
	if err != nil {
		return nil, err
	}

	var data LookupData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("decode lookup data: %w", err)
	}
	return &data, nil
}

// LookupSelection asks the Python process to lemmatize selected text and look
// up the resulting lemma in the dictionary.
func (r *Runner) LookupSelection(text string) (*SelectionLookupData, error) {
	id := r.nextID()
	raw, err := r.call(id, LookupSelectionRequest{
		ID:   id,
		Type: requestTypeLookupSelection,
		Text: text,
	})
	if err != nil {
		return nil, err
	}

	var data SelectionLookupData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("decode selection lookup data: %w", err)
	}
	return &data, nil
}

// call sends one request line and reads its response, returning the raw data
// payload for successful responses.
func (r *Runner) call(reqID string, req any) (json.RawMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.ensureStartedLocked(); err != nil {
		return nil, err
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encode Python request: %w", err)
	}
	payload = append(payload, '\n')

	if _, err := r.stdin.Write(payload); err != nil {
		r.stopLocked()
		return nil, fmt.Errorf("send request to Python process: %w", err)
	}

	line, err := r.stdout.ReadBytes('\n')
	if err != nil {
		r.stopLocked()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("Python process terminated unexpectedly")
		}
		return nil, fmt.Errorf("read response from Python process: %w", err)
	}

	var resp responseEnvelope
	if err := json.Unmarshal(line, &resp); err != nil {
		r.stopLocked()
		return nil, fmt.Errorf("decode Python response: %w", err)
	}
	if resp.ID != reqID {
		r.stopLocked()
		return nil, fmt.Errorf("response id mismatch: got %q, want %q", resp.ID, reqID)
	}
	if !resp.Success {
		if resp.Error == nil {
			return nil, errors.New("Python process returned an error without details")
		}
		return nil, resp.Error
	}
	if len(resp.Data) == 0 || string(resp.Data) == "null" {
		r.stopLocked()
		return nil, errors.New("Python response is missing data")
	}

	return resp.Data, nil
}

// Close shuts down the Python process cleanly by closing stdin (the process
// exits on EOF) and waits for it to terminate.
func (r *Runner) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cmd == nil {
		return nil
	}
	if r.stdin != nil {
		_ = r.stdin.Close()
		r.stdin = nil
	}
	err := r.cmd.Wait()
	r.cmd = nil
	r.stdout = nil
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil
		}
		return fmt.Errorf("wait for Python process: %w", err)
	}
	return nil
}

func (r *Runner) ensureStartedLocked() error {
	if r.cmd != nil {
		return nil
	}
	if r.pythonPath == "" || r.scriptPath == "" {
		return errors.New("Python interpreter path and script path are required")
	}
	if _, err := os.Stat(r.pythonPath); err != nil {
		return fmt.Errorf("Python interpreter not found: %w", err)
	}
	if _, err := os.Stat(r.scriptPath); err != nil {
		return fmt.Errorf("Python NLP script not found: %w", err)
	}

	cmd := exec.Command(r.pythonPath, r.scriptPath)
	// Windows builds use the GUI subsystem, where os.Stderr has no valid
	// handle; attaching it would make process start fail.
	if runtime.GOOS != "windows" {
		cmd.Stderr = os.Stderr
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("create Python stdin pipe: %w", err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return fmt.Errorf("create Python stdout pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return fmt.Errorf("start Python process: %w", err)
	}

	r.cmd = cmd
	r.stdin = stdin
	r.stdout = bufio.NewReader(stdoutPipe)
	return nil
}

// stopLocked terminates the current process and clears state so the next
// call starts a fresh process.
func (r *Runner) stopLocked() {
	if r.cmd == nil {
		return
	}
	if r.stdin != nil {
		_ = r.stdin.Close()
		r.stdin = nil
	}
	if r.cmd.Process != nil {
		_ = r.cmd.Process.Kill()
	}
	_ = r.cmd.Wait()
	r.cmd = nil
	r.stdout = nil
}
