package server

import (
	policy "agent-shield/internal/agent-shield/policy"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
)

func (s *Server) startDecideSocket() (string, error) {
	path := filepath.Join(os.TempDir(), fmt.Sprintf("agent-shield-%d.sock", os.Getpid()))
	_ = os.Remove(path)

	ln, err := net.Listen("unix", path)
	if err != nil {
		return "", err
	}
	_ = os.Chmod(path, 0o600)

	s.sockListener = ln
	s.sockPath = path
	go s.serveDecideSocket()

	return path, nil
}

func (s *Server) serveDecideSocket() {
	defer s.markDone()
	for {
		conn, err := s.sockListener.Accept()
		if err != nil {
			return
		}
		go s.handleDecideConn(conn)
	}
}

func (s *Server) handleDecideConn(conn net.Conn) {
	defer conn.Close()

	var t policy.Target
	if err := json.NewDecoder(conn).Decode(&t); err != nil {
		return
	}

	decision := s.decider.Decide(t)
	_ = json.NewEncoder(conn).Encode(decision)
}
