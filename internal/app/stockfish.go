package app

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/notnil/chess"
)

type StockfishEngine struct {
	cmd        *exec.Cmd
	stdin      *bufio.Writer
	stdout     *bufio.Scanner
	elo        int
	path       string
	running    bool
	outputChan chan string
	ready      bool
}

func NewStockfishEngine(path string, elo int) (*StockfishEngine, error) {
	sf := &StockfishEngine{
		elo:     elo,
		path:    path,
		running: false,
	}

	if err := sf.start(); err != nil {
		return nil, err
	}

	return sf, nil
}

func (sf *StockfishEngine) start() error {
	if sf.path == "" {
		sf.path = "stockfish" // Try default path
	}

	cmd := exec.Command(sf.path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start Stockfish: %w. Make sure Stockfish is installed and in your PATH", err)
	}

	sf.cmd = cmd
	sf.stdin = bufio.NewWriter(stdin)
	sf.stdout = bufio.NewScanner(stdout)
	sf.running = true
	sf.outputChan = make(chan string, 100)

	// Read Stockfish output in a dedicated goroutine
	go func() {
		for sf.stdout.Scan() {
			line := sf.stdout.Text()
			select {
			case sf.outputChan <- line:
			default:
				// Channel full, skip this line (shouldn't happen normally)
			}
		}
		close(sf.outputChan)
	}()

	// Send UCI initialization commands
	// Give Stockfish a moment to start up
	time.Sleep(100 * time.Millisecond)

	sf.sendCommand("uci")

	// Wait for uciok - with a more lenient approach
	timeout := time.After(3 * time.Second)
	uciokReceived := false
	linesRead := 0
	for !uciokReceived && linesRead < 50 {
		select {
		case line, ok := <-sf.outputChan:
			if !ok {
				return fmt.Errorf("stockfish output closed during initialization")
			}
			linesRead++
			lineLower := strings.ToLower(line)
			if strings.Contains(lineLower, "uciok") {
				uciokReceived = true
				break
			}
		case <-timeout:
			// Continue anyway - some Stockfish versions might not send uciok
			break
		}
	}

	// Send options
	sf.sendCommand(fmt.Sprintf("setoption name UCI_LimitStrength value true"))
	time.Sleep(50 * time.Millisecond)
	sf.sendCommand(fmt.Sprintf("setoption name UCI_Elo value %d", sf.elo))
	time.Sleep(50 * time.Millisecond)
	sf.sendCommand("isready")

	// Wait for readyok - also more lenient
	timeout = time.After(3 * time.Second)
	readyokReceived := false
	linesRead = 0
	for !readyokReceived && linesRead < 50 {
		select {
		case line, ok := <-sf.outputChan:
			if !ok {
				// Continue anyway - Stockfish should be ready
				break
			}
			linesRead++
			lineLower := strings.ToLower(line)
			if strings.Contains(lineLower, "readyok") {
				readyokReceived = true
				break
			}
		case <-timeout:
			// Continue anyway - assume ready
			break
		}
	}

	// Mark as ready
	sf.ready = true
	return nil
}

func (sf *StockfishEngine) sendCommand(cmd string) error {
	if !sf.running {
		return fmt.Errorf("stockfish engine is not running")
	}
	_, err := sf.stdin.WriteString(cmd + "\n")
	if err != nil {
		return err
	}
	return sf.stdin.Flush()
}

func (sf *StockfishEngine) GetBestMove(game *chess.Game, depth int) (*chess.Move, error) {
	if !sf.running || !sf.ready {
		return nil, fmt.Errorf("stockfish engine is not ready")
	}

	pos := game.Position()
	moves := game.Moves()

	// Set position - use moves if available, otherwise use FEN
	if len(moves) > 0 {
		// Build move list in UCI format by replaying moves
		uciNotation := chess.UCINotation{}
		var uciMoves []string

		// Create a temporary game to encode moves properly
		tempGame := chess.NewGame()
		for _, move := range moves {
			// Get the position before this move
			tempPos := tempGame.Position()
			uciMove := uciNotation.Encode(tempPos, move)
			uciMoves = append(uciMoves, uciMove)
			tempGame.Move(move)
		}

		if len(uciMoves) > 0 {
			sf.sendCommand(fmt.Sprintf("position startpos moves %s", strings.Join(uciMoves, " ")))
		} else {
			sf.sendCommand("position startpos")
		}
	} else {
		sf.sendCommand("position startpos")
	}

	// Set thinking depth
	sf.sendCommand(fmt.Sprintf("go depth %d", depth))

	// Read response from output channel
	var bestMove string
	timeout := time.After(10 * time.Second)

	for {
		select {
		case line, ok := <-sf.outputChan:
			if !ok {
				return nil, fmt.Errorf("stockfish output channel closed")
			}
			if strings.HasPrefix(line, "bestmove") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					bestMove = parts[1]
				}
				if bestMove == "" || bestMove == "(none)" {
					return nil, fmt.Errorf("no move found")
				}
				// Parse and return the move
				uciNotation := chess.UCINotation{}
				move, err := uciNotation.Decode(pos, bestMove)
				if err != nil {
					return nil, fmt.Errorf("failed to parse move %s: %w", bestMove, err)
				}
				return move, nil
			}
		case <-timeout:
			return nil, fmt.Errorf("stockfish timeout")
		}
	}

}

func (sf *StockfishEngine) SetElo(elo int) error {
	sf.elo = elo
	if sf.running && sf.ready {
		if err := sf.sendCommand(fmt.Sprintf("setoption name UCI_Elo value %d", elo)); err != nil {
			return err
		}
		// Send isready to apply the change
		if err := sf.sendCommand("isready"); err != nil {
			return err
		}
		// Consume the readyok response
		timeout := time.After(2 * time.Second)
		select {
		case line := <-sf.outputChan:
			if strings.Contains(strings.ToLower(line), "readyok") {
			}
		case <-timeout:
		}
	}
	return nil
}

func (sf *StockfishEngine) Close() error {
	if !sf.running {
		return nil
	}
	sf.running = false
	sf.sendCommand("quit")
	return sf.cmd.Wait()
}

// FindStockfishPath tries to find Stockfish in common locations
func FindStockfishPath() (string, error) {
	// First, try to find stockfish in PATH (fastest, no execution)
	if path, err := exec.LookPath("stockfish"); err == nil {
		return path, nil
	}

	// Try common absolute paths
	paths := []string{
		"/usr/local/bin/stockfish",
		"/usr/bin/stockfish",
		"/opt/homebrew/bin/stockfish",
	}

	for _, path := range paths {
		// Check if file exists (fast, no execution)
		if _, err := os.Stat(path); err == nil {
			// File exists, verify it's executable
			if info, err := os.Stat(path); err == nil {
				if info.Mode().Perm()&0111 != 0 {
					return path, nil
				}
			}
		}
	}

	return "", fmt.Errorf("stockfish not found. Please install Stockfish or specify the path in config")
}

// CheckStockfishInstalled checks if Stockfish is installed
func CheckStockfishInstalled() (bool, string) {
	path, err := FindStockfishPath()
	if err != nil {
		return false, ""
	}
	return true, path
}
