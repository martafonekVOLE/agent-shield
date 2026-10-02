package proxy

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

type Proxy struct {
	ln     net.Listener
	server *http.Server
	log    *slog.Logger
}

func New(log *slog.Logger) *Proxy {
	return &Proxy{log: log}
}

func (p *Proxy) Start() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	p.ln = ln
	p.server = &http.Server{Handler: p}
	go p.server.Serve(ln)

	return ln.Addr().String(), nil
}

func (p *Proxy) Close() error {
	if p.server != nil {
		_ = p.server.Close()
	}
	if p.ln != nil {
		return p.ln.Close()
	}
	return nil
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.handleConnect(w, r)
		return
	}
	p.handleForward(w, r)
}

func (p *Proxy) handleConnect(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}

	dialCtx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	upstream, err := (&net.Dialer{}).DialContext(dialCtx, "tcp", r.Host)
	if err != nil {
		p.logEntry(host, "block", "dial failed: "+err.Error(), "error")
		http.Error(w, "agent-shield: upstream connect failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer upstream.Close()

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		p.logEntry(host, "block", "hijack unsupported", "error")
		http.Error(w, "agent-shield: proxy error", http.StatusInternalServerError)
		return
	}
	client, _, err := hijacker.Hijack()
	if err != nil {
		p.logEntry(host, "block", "hijack failed: "+err.Error(), "error")
		return
	}
	defer client.Close()

	if _, err := client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return
	}

	p.logEntry(host, "allow", "", "default")

	done := make(chan struct{}, 2)
	go func() { io.Copy(upstream, client); done <- struct{}{} }() //nolint:errcheck
	go func() { io.Copy(client, upstream); done <- struct{}{} }() //nolint:errcheck
	<-done
}

func (p *Proxy) handleForward(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Hostname()

	outReq := r.Clone(r.Context())
	outReq.RequestURI = ""
	removeHopByHopHeaders(outReq.Header)

	resp, err := http.DefaultTransport.RoundTrip(outReq)
	if err != nil {
		p.logEntry(host, "block", "forward failed: "+err.Error(), "error")
		http.Error(w, "agent-shield: forward failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	p.logEntry(host, "allow", "", "default")

	removeHopByHopHeaders(resp.Header)
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body) //nolint:errcheck
}

func (p *Proxy) logEntry(host, action, errMsg, source string) {
	p.log.Info("decision", "host", host, "action", action, "source", source, "error", errMsg)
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
	// Also drop anything listed in a Connection header, per RFC 7230 6.1.
	if conn := h.Get("Connection"); conn != "" {
		for _, name := range strings.Split(conn, ",") {
			h.Del(strings.TrimSpace(name))
		}
	}
}
