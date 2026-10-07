package server

import (
	policy "agent-shield/internal/agent-shield/policy"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	dialTimeout              = 10 * time.Second
	connectEstablishedStatus = "HTTP/1.1 200 Connection Established\r\n\r\n"
	agentShieldErrorPrefix   = "agent-shield: "
)

const (
	actionAllow = "allow"
	actionBlock = "block"
	sourceError = "error"
)

func (s *Server) handleConnection(w http.ResponseWriter, r *http.Request) {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}

	decision := s.decider.Decide(policy.Target{Host: host, Port: port})
	if decision.Action == policy.Block {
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

func (s *Server) handleForwarding(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Hostname()

	decision := s.decider.Decide(policy.Target{Host: host, URL: r.URL.String(), PlainHTTP: true})
	if decision.Action == policy.Block {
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
