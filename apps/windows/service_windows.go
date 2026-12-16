//go:build windows

package main

import (
	"log"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
)

const createNoWindow = 0x08000000

// Service starts darvazehd.exe (next to Darvazeh.exe) in the background when
// nothing answers on the API port, restarts it if it exits, and stops it on
// quit. If another darvazehd already answers, it is used and left alone.
type Service struct {
	Exe    string
	Port   int
	Client *Client

	mu      sync.Mutex
	cmd     *exec.Cmd
	exited  chan struct{}
	started time.Time
}

func NewService(dir string, port int, c *Client) *Service {
	return &Service{Exe: filepath.Join(dir, "darvazehd.exe"), Port: port, Client: c}
}

// Ensure starts darvazehd unless it is answering or was started less than
// a few seconds ago.
func (s *Service) Ensure() {
	if s.Client.Alive() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd != nil {
		select {
		case <-s.exited:
			s.cmd = nil
		default:
			if time.Since(s.started) < 10*time.Second {
				return // still starting
			}
			_ = s.cmd.Process.Kill() // hung
			<-s.exited
			s.cmd = nil
		}
	}
	cmd := exec.Command(s.Exe, "-port", strconv.Itoa(s.Port))
	cmd.Dir = filepath.Dir(s.Exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		log.Printf("start %s: %v", s.Exe, err)
		return
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	s.cmd, s.exited, s.started = cmd, exited, time.Now()
	log.Printf("started darvazehd (pid %d)", cmd.Process.Pid)
}

// Stop ends the darvazehd this app started. Browsers then go DIRECT.
func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd == nil {
		return
	}
	_ = s.cmd.Process.Kill()
	select {
	case <-s.exited:
	case <-time.After(3 * time.Second):
	}
	s.cmd = nil
}
