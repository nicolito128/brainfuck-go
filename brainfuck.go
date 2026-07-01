package brainfuck

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

var (
	ErrPtrOutOfBounds       = errors.New("ptr position out of bounds")
	ErrOpenBracketNotMatch  = errors.New("open '[' not matched")
	ErrCloseBracketNotFound = errors.New("close ']' not found")
)

type State []byte

type Machine struct {
	state     State
	loopstack []int
	ptr       int
	rw        *bufio.ReadWriter
}

func New(stateLen int, rd io.Reader, w io.Writer) *Machine {
	if stateLen < 0 {
		stateLen = 30000
	}
	if rd == nil {
		rd = os.Stdin
	}
	if w == nil {
		w = os.Stdout
	}
	rw := bufio.NewReadWriter(bufio.NewReader(rd), bufio.NewWriter(w))

	return &Machine{
		state:     make(State, stateLen),
		loopstack: make([]int, 0),
		rw:        rw,
	}
}

func (m *Machine) Exec(program string) error {
	jumps := make(map[int]int)
	stack := make([]int, 0)

	for i := 0; i < len(program); i++ {
		char := program[i]
		switch char {
		case '[':
			stack = append(stack, i)
		case ']':
			if len(stack) == 0 {
				return ErrCloseBracketNotFound
			}
			openPos := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			jumps[openPos] = i
			jumps[i] = openPos
		}
	}

	if len(stack) > 0 {
		return ErrOpenBracketNotMatch
	}

	for i := 0; i < len(program); i++ {
		char := program[i]

		switch char {
		case '>':
			if err := m.Forward(); err != nil {
				return err
			}
		case '<':
			if err := m.Backward(); err != nil {
				return err
			}
		case '+':
			m.Inc()
		case '-':
			m.Dec()
		case ',':
			m.Read()
		case '.':
			m.Write()
		case '[':
			if m.Cell() == 0 {
				i = jumps[i]
			}
		case ']':
			if m.Cell() != 0 {
				i = jumps[i]
			}
		default:

		}

	}

	return nil
}

func (m *Machine) ExecFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("could not read file: %w", err)
	}

	return m.Exec(string(content))
}

func (m *Machine) Position() int {
	return m.ptr
}

func (m *Machine) Cell() byte {
	return m.state[m.ptr]
}

func (m *Machine) State() State {
	return slices.Clone(m.state)
}

func (m *Machine) Forward() error {
	if m.ptr+1 >= len(m.state) {
		return ErrPtrOutOfBounds
	}

	m.ptr++
	return nil
}

func (m *Machine) Backward() error {
	if m.ptr-1 < 0 {
		return ErrPtrOutOfBounds
	}

	m.ptr--
	return nil
}

func (m *Machine) Inc() {
	m.state[m.ptr]++
}

func (m *Machine) Dec() {
	m.state[m.ptr]--
}

func (m *Machine) Read() error {
	reader := m.rw.Reader

	for reader.Buffered() > 0 {
		b, err := reader.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
		if b == '\n' || b == '\r' {
			continue
		}

		m.state[m.ptr] = b
		return nil
	}

	b, err := reader.ReadByte()
	if err != nil {
		if errors.Is(err, io.EOF) {
			m.state[m.ptr] = 0
			return nil
		}
		return err
	}

	m.state[m.ptr] = b
	return nil
}

func (m *Machine) Write() error {
	err := m.rw.WriteByte(m.Cell())
	if err != nil {
		return err
	}
	return m.rw.Flush()
}
