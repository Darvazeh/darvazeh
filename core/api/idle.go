package api

import "sync"

// Idle is a placeholder Controller that keeps settings but never connects.
// It lets UIs be built against the Go core while the real controller is ported.
type Idle struct {
	mu          sync.Mutex
	mode        string
	autoConnect bool
}

func NewIdle() *Idle { return &Idle{mode: "iran"} }

func (i *Idle) Status() Status {
	i.mu.Lock()
	defer i.mu.Unlock()
	return Status{State: "disconnected", Mode: i.mode, AutoConnect: i.autoConnect,
		Servers: []Server{}, StaleBrowsers: []string{}}
}

func (i *Idle) Log(int) []string { return []string{} }
func (i *Idle) Connect()         {}
func (i *Idle) Disconnect()      {}
func (i *Idle) SetMode(mode string) {
	if mode == "iran" || mode == "all" {
		i.mu.Lock()
		i.mode = mode
		i.mu.Unlock()
	}
}
func (i *Idle) SetAutoConnect(on bool) { i.mu.Lock(); i.autoConnect = on; i.mu.Unlock() }
func (i *Idle) Use(string)             {}
func (i *Idle) Update()                {}
func (i *Idle) Add(string) bool        { return false }
func (i *Idle) RestartBrowser(string)  {}
