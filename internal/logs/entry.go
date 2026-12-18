// Package logs reads access logs and normalizes individual HTTP exchanges.
package logs

import (
	"encoding/json"
	"errors"
	"math"
	"net"
	"strings"
	"time"
)

type Entry struct {
	At                                                      time.Time
	File, Raw                                               string
	Domain, Host, IP, RemoteIP, Method, URI, Path, Protocol string
	Agent, Referer, Accept, Fetch, ContentType              string
	Status                                                  int
	Sent, Received                                          int64
	Duration                                                time.Duration
	Class, Reason                                           string
}

type Decoder func(line string) (Entry, error)

func Caddy(line string) (Entry, error) {
	var c struct {
		TS      *float64
		Request struct {
			Remote                   string `json:"remote_ip"`
			Client                   string `json:"client_ip"`
			Host, Method, URI, Proto string
			Headers                  map[string][]string
		}
		Status   *int
		Size     int64
		Read     int64 `json:"bytes_read"`
		Duration float64
		Response map[string][]string `json:"resp_headers"`
	}
	if err := json.Unmarshal([]byte(line), &c); err != nil {
		return Entry{}, err
	}
	r := c.Request
	if c.TS == nil || *c.TS < 0 || *c.TS >= 253402300800 || c.Status == nil || *c.Status < 0 || *c.Status > 999 || r.Method == "" || r.URI == "" || c.Duration < 0 || c.Duration >= float64(math.MaxInt64)/1e9 {
		return Entry{}, errors.New("entrée HTTP incomplète ou invalide")
	}
	sec, frac := math.Modf(*c.TS)
	domain := r.Host
	if h, _, err := net.SplitHostPort(domain); err == nil {
		domain = h
	}
	ip := r.Client
	if ip == "" {
		ip = r.Remote
	}
	path, _, _ := strings.Cut(r.URI, "?")
	mime, _, _ := strings.Cut(header(c.Response, "Content-Type"), ";")
	return Entry{
		At: time.Unix(int64(sec), int64(math.Round(frac*1e9))), Raw: line,
		Host: r.Host, Domain: strings.ToLower(strings.TrimSuffix(domain, ".")),
		IP: ip, RemoteIP: r.Remote, Method: r.Method, URI: r.URI, Path: path, Protocol: r.Proto,
		Agent: header(r.Headers, "User-Agent"), Accept: header(r.Headers, "Accept"), Fetch: header(r.Headers, "Sec-Fetch-Mode"), Referer: header(r.Headers, "Referer"), ContentType: mime,
		Status: *c.Status, Sent: c.Size, Received: c.Read, Duration: time.Duration(math.Round(c.Duration * 1e9)),
	}, nil
}

func header(h map[string][]string, key string) string {
	for k, v := range h {
		if len(v) > 0 && strings.EqualFold(k, key) {
			return v[0]
		}
	}
	return ""
}
