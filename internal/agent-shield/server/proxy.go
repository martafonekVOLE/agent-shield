package server

import (
	policy2 "agent-shield/internal/agent-shield/resolver"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	listenAddr               = "127.0.0.1:0"
	dialTimeout              = 10 * time.Second
	connectEstablishedStatus = "HTTP/1.1 200 Connection Established\r\n\r\n"
	agentShieldErrorPrefix   = "agent-shield: "
)

const (
	actionAllow = "allow"
	actionBlock = "block"
	sourceError = "error"
)

type Server struct {
	listener net.Listener
	server   *http.Server
	log      *slog.Logger
	decider  *policy2.Decider
}

func New(log *slog.Logger, decider *policy2.Decider) *Server {
	return &Server{
		log:     log,
		decider: decider,
	}
}

func (s *Server) Start() (string, error) {
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return "", err
	}
	s.listener = ln
	s.server = &http.Server{
		Handler: s,
	}
	go s.server.Serve(ln)

	return ln.Addr().String(), nil
}

func (s *Server) Close() error {
	if s.server != nil {
		_ = s.server.Close()
	}
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		s.handleConnect(w, r)
		return
	}
	s.handleForward(w, r)
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}

	decision := s.decider.Decide(policy2.Target{Host: host, Port: port})
	if decision.Action == policy2.Block {
		s.logEntry(host, actionBlock, decision.Reason, decision.Source)
		http.Error(w, decision.Message(), http.StatusForbidden)
		return
	}

	dialCtx, cancel := context.WithTimeout(r.Context(), dialTimeout)
	defer cancel()

	upstream, err := (&net.Dialer{}).DialContext(dialCtx, "tcp", r.Host)
	if err != nil {
		s.logEntry(host, actionBlock, "dial failed: "+err.Error(), sourceError)
		http.Error(w, agentShieldErrorPrefix+"upstream connect failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer upstream.Close()

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		s.logEntry(host, actionBlock, "hijack unsupported", sourceError)
		http.Error(w, agentShieldErrorPrefix+"proxy error", http.StatusInternalServerError)
		return
	}

	client, _, err := hijacker.Hijack()
	if err != nil {
		s.logEntry(host, actionBlock, "hijack failed: "+err.Error(), sourceError)
		return
	}
	defer client.Close()

	_, err = client.Write([]byte(connectEstablishedStatus))
	if err != nil {
		return
	}

	s.logEntry(host, actionAllow, "", decision.Source)

	done := make(chan struct{}, 2)
	go func() { io.Copy(upstream, client); done <- struct{}{} }() //nolint:errcheck
	go func() { io.Copy(client, upstream); done <- struct{}{} }() //nolint:errcheck
	<-done
}

func (s *Server) handleForward(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Hostname()

	decision := s.decider.Decide(policy2.Target{Host: host, URL: r.URL.String()})
	if decision.Action == policy2.Block {
		s.logEntry(host, actionBlock, decision.Reason, decision.Source)
		http.Error(w, decision.Message(), http.StatusForbidden)
		return
	}

	outReq := r.Clone(r.Context())
	outReq.RequestURI = ""
	removeHopByHopHeaders(outReq.Header)

	resp, err := http.DefaultTransport.RoundTrip(outReq)
	if err != nil {
		s.logEntry(host, actionBlock, "forward failed: "+err.Error(), sourceError)
		http.Error(w, agentShieldErrorPrefix+"forward failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	s.logEntry(host, actionAllow, "", decision.Source)

	removeHopByHopHeaders(resp.Header)
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body) //nolint:errcheck
}

func (s *Server) logEntry(host, action, errMsg, source string) {
	s.log.Info("decision", "host", host, "action", action, "source", source, "error", errMsg)
}

var hopByHop = []string{
	"Connection", "Proxy-Connection", "Keep-Alive",
	"Transfer-Encoding", "Upgrade", "Te", "Trailer",
	"Proxy-Authenticate", "Proxy-Authorization",
}

func removeHopByHopHeaders(h http.Header) {
	for _, header := range hopByHop {
		h.Del(header)
	}
	if conn := h.Get("Connection"); conn != "" {
		for _, name := range strings.Split(conn, ",") {
			h.Del(strings.TrimSpace(name))
		}
	}
}
