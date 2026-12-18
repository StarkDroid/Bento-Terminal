package agent

import (
	"bytes"
	"io"
	"os"
	"sync"
	"sync/atomic"

	"github.com/hinshun/vt10x"
)

type Session struct {
	provider Provider
	proc     termProcess
	emu      vt10x.Terminal
	onExit   func(error)

	pasteMu sync.Mutex
	paste   bool

	closeOnce sync.Once
	detached  atomic.Bool
}

const (
	bracketedPasteOn  = "\x1b[?2004h"
	bracketedPasteOff = "\x1b[?2004l"
)

type processSpec struct {
	dir     string
	command string
	env     []string
	cols    int
	rows    int
}

type termProcess interface {
	io.ReadWriteCloser
	Resize(cols, rows int) error
	Wait() error
}

func StartSession(dir string, p Provider, width, height int, onOutput func(), onExit func(error)) (*Session, error) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	proc, err := startProcess(processSpec{
		dir:     dir,
		command: p.Command,
		env:     sessionEnv(),
		cols:    width,
		rows:    height,
	})
	if err != nil {
		return nil, err
	}
	s := &Session{
		provider: p,
		proc:     proc,
		emu:      vt10x.New(vt10x.WithSize(width, height), vt10x.WithWriter(io.Discard)),
		onExit:   onExit,
	}
	go s.read(onOutput)
	return s, nil
}

func sessionEnv() []string {
	return append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
}

func (s *Session) read(onOutput func()) {
	buf := make([]byte, 32*1024)
	var pending []byte
	var scan []byte
	for {
		n, err := s.proc.Read(buf)
		if n > 0 {
			scan = append(scan, buf[:n]...)
			s.applyPasteModes(scan)
			if len(scan) > 16 {
				scan = append(scan[:0], scan[len(scan)-16:]...)
			}
			pending = append(pending, buf[:n]...)
			written, _ := s.emu.Write(pending)
			if written < 0 {
				written = 0
			}
			pending = append(pending[:0], pending[written:]...)
			if onOutput != nil {
				onOutput()
			}
		}
		if err != nil {
			break
		}
	}
	werr := s.proc.Wait()
	s.closeProc()
	if s.detached.Load() {
		werr = nil
	}
	if s.onExit != nil {
		s.onExit(werr)
	}
}

func (s *Session) closeProc() {
	s.closeOnce.Do(func() {
		_ = s.proc.Close()
	})
}

func (s *Session) Write(p []byte) error {
	if s == nil || s.proc == nil {
		return nil
	}
	_, err := s.proc.Write(p)
	return err
}

func (s *Session) Resize(width, height int) error {
	if s == nil || s.proc == nil {
		return nil
	}
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	s.emu.Resize(width, height)
	return s.proc.Resize(width, height)
}

func (s *Session) Screen() vt10x.Terminal {
	if s == nil {
		return nil
	}
	return s.emu
}

func (s *Session) Provider() Provider {
	if s == nil {
		return Provider{}
	}
	return s.provider
}

func (s *Session) applyPasteModes(data []byte) {
	on := bytes.LastIndex(data, []byte(bracketedPasteOn))
	off := bytes.LastIndex(data, []byte(bracketedPasteOff))
	if on < 0 && off < 0 {
		return
	}
	s.pasteMu.Lock()
	s.paste = on > off
	s.pasteMu.Unlock()
}

func (s *Session) BracketedPaste() bool {
	if s == nil {
		return false
	}
	s.pasteMu.Lock()
	defer s.pasteMu.Unlock()
	return s.paste
}

func (s *Session) Close() {
	if s == nil {
		return
	}
	s.detached.Store(true)
	s.closeProc()
}
