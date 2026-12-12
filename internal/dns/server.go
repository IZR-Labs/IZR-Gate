package dns

import (
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"

	"github.com/izr-labs/izr-gate/internal/filtering"
	"github.com/izr-labs/izr-gate/internal/logs"
)

type Server struct {
	Address  string
	Upstream string
	Filter   *filtering.Engine
	Logger   *logs.Logger

	mu        sync.Mutex
	udpServer *dns.Server
	tcpServer *dns.Server
	errors    chan error
	started   bool
}

func New(address, upstream string, filter *filtering.Engine, logger *logs.Logger) *Server {
	return &Server{
		Address:  address,
		Upstream: upstream,
		Filter:   filter,
		Logger:   logger,
		errors:   make(chan error, 2),
	}
}

// Start opens UDP and TCP listeners before returning.
func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return errors.New("DNS server is already running")
	}

	if s.Address == "" {
		return errors.New("DNS listen address is empty")
	}

	if s.Upstream == "" {
		return errors.New("upstream DNS address is empty")
	}

	udpConn, err := net.ListenPacket("udp", s.Address)
	if err != nil {
		return fmt.Errorf("open DNS UDP listener: %w", err)
	}

	tcpListener, err := net.Listen("tcp", s.Address)
	if err != nil {
		_ = udpConn.Close()
		return fmt.Errorf("open DNS TCP listener: %w", err)
	}

	handler := dns.HandlerFunc(s.handle)

	s.udpServer = &dns.Server{
		PacketConn: udpConn,
		Handler:    handler,
	}

	s.tcpServer = &dns.Server{
		Listener: tcpListener,
		Handler:  handler,
	}

	s.started = true

	go s.serve(s.udpServer, "UDP")
	go s.serve(s.tcpServer, "TCP")

	return nil
}

func (s *Server) serve(server *dns.Server, protocol string) {
	if err := server.ActivateAndServe(); err != nil {
		s.errors <- fmt.Errorf("DNS %s server: %w", protocol, err)
	}
}

// Errors reports unexpected listener failures.
func (s *Server) Errors() <-chan error {
	return s.errors
}

// Shutdown gracefully stops both DNS listeners.
func (s *Server) Shutdown() error {
	s.mu.Lock()

	if !s.started {
		s.mu.Unlock()
		return nil
	}

	udpServer := s.udpServer
	tcpServer := s.tcpServer
	s.started = false

	s.mu.Unlock()

	var wg sync.WaitGroup
	var mu sync.Mutex
	var shutdownErrors []error

	shutdown := func(server *dns.Server) {
		defer wg.Done()

		if server == nil {
			return
		}

		if err := server.Shutdown(); err != nil {
			mu.Lock()
			shutdownErrors = append(shutdownErrors, err)
			mu.Unlock()
		}
	}

	wg.Add(2)
	go shutdown(udpServer)
	go shutdown(tcpServer)
	wg.Wait()

	return errors.Join(shutdownErrors...)
}

func (s *Server) handle(w dns.ResponseWriter, req *dns.Msg) {
	if req == nil || len(req.Question) == 0 {
		return
	}

	question := req.Question[0]
	domain := strings.TrimSuffix(strings.ToLower(question.Name), ".")

	if domain == "" {
		return
	}

	client := w.RemoteAddr().String()

	if s.Filter != nil && s.Filter.IsBlocked(domain) {
		response := new(dns.Msg)
		response.SetReply(req)
		response.Rcode = dns.RcodeNameError

		if err := w.WriteMsg(response); err != nil {
			log.Printf("DNS blocked response error: %v", err)
		}

		s.record(domain, "blocked", client)
		return
	}

	clientDNS := &dns.Client{
		Net:     "udp",
		Timeout: 4 * time.Second,
	}

	response, _, err := clientDNS.Exchange(req, s.Upstream)
	if err != nil {
		log.Printf("DNS upstream error for %s: %v", domain, err)
		s.record(domain, "error", client)

		failure := new(dns.Msg)
		failure.SetReply(req)
		failure.Rcode = dns.RcodeServerFailure

		if writeErr := w.WriteMsg(failure); writeErr != nil {
			log.Printf("DNS failure response error: %v", writeErr)
		}
		return
	}

	if response == nil {
		return
	}

	if err := w.WriteMsg(response); err != nil {
		log.Printf("DNS response write error: %v", err)
		return
	}

	s.record(domain, "allowed", client)
}

func (s *Server) record(domain, action, client string) {
	if s.Logger == nil {
		return
	}

	entry := logs.Entry{
		Time:   time.Now().UTC(),
		Domain: domain,
		Action: action,
		Client: client,
	}

	if err := s.Logger.Record(entry); err != nil {
		log.Printf("DNS query log error: %v", err)
	}
}
