package dns

import (
	"log"
	"net"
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
}

func New(address, upstream string, filter *filtering.Engine, logger *logs.Logger) *Server {
	return &Server{
		Address:  address,
		Upstream: upstream,
		Filter:   filter,
		Logger:   logger,
	}
}

func (s *Server) Start() error {
	server := &dns.Server{
		Addr:    s.Address,
		Net:     "udp",
		Handler: dns.HandlerFunc(s.handle),
	}

	log.Printf("DNS server listening on %s", s.Address)
	return server.ListenAndServe()
}

func (s *Server) handle(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		return
	}

	question := r.Question[0]
	domain := dns.Fqdn(question.Name)
	clientHost, _, _ := net.SplitHostPort(w.RemoteAddr().String())

	if s.Filter != nil && s.Filter.IsBlocked(domain) {
		response := new(dns.Msg)
		response.SetReply(r)
		response.Rcode = dns.RcodeNameError

		_ = w.WriteMsg(response)

		if s.Logger != nil {
			_ = s.Logger.Record(logs.Entry{
				Domain: domain,
				Action: "blocked",
				Client: clientHost,
			})
		}
		return
	}

	client := &dns.Client{
		Net:     "udp",
		Timeout: 4 * time.Second,
	}

	response, _, err := client.Exchange(r, s.Upstream)
	if err != nil {
		failure := new(dns.Msg)
		failure.SetReply(r)
		failure.Rcode = dns.RcodeServerFailure
		_ = w.WriteMsg(failure)
		return
	}

	_ = w.WriteMsg(response)

	if s.Logger != nil {
		_ = s.Logger.Record(logs.Entry{
			Domain: domain,
			Action: "allowed",
			Client: clientHost,
		})
	}
}
