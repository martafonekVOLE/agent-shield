package server

import (
	policy "agent-shield/internal/agent-shield/policy"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
)

const listenAddr = "127.0.0.1:0"

type Server struct {
	listener     net.Listener
	server       *http.Server
	log          *slog.Logger
	decider      *policy.DecisionMaker
	sockListener net.Listener
	sockPath     string
	done         chan struct{}
	doneOnce     sync.Once
}

func New(log *slog.Logger, decider *policy.DecisionMaker) *Server {
	return &Server{
		log:     log,
		decider: decider,
		done:    make(chan struct{}),
	}
}

func (s *Server) Start() (addr string, sockPath string, err error) {
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return "", "", err
	}
	s.listener = ln
	s.server = &http.Server{
		Handler: s,
	}
	go func() {
		_ = s.server.Serve(ln)
		s.markDone()
	}()

	sockPath, err = s.startDecideSocket()
	if err != nil {
		_ = s.Close()
		return "", "", err
	}

	return ln.Addr().String(), sockPath, nil
}

// Done is closed once the proxy listener or the decide-socket stops, whether
// from a deliberate Close() or an unexpected failure. Callers that only care
// about the latter should check it alongside the agent's own exit (see
// agents.Run) — by the time Close() fires normally, nobody is selecting on it.
func (s *Server) Done() <-chan struct{} {
	return s.done
}

func (s *Server) markDone() {
	s.doneOnce.Do(func() { close(s.done) })
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		s.handleConnection(w, r)
		return
	}
	s.handleForwarding(w, r)
}

func (s *Server) Close() error {
	if s.server != nil {
		_ = s.server.Close()
	}
	if s.sockListener != nil {
		_ = s.sockListener.Close()
	}
	if s.sockPath != "" {
		_ = os.Remove(s.sockPath)
	}
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}
