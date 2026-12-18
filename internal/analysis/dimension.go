package analysis

import (
	"cmp"
	"strconv"
	"strings"
	"time"

	"excad/internal/logs"
)

type Dimension string

const (
	Domain    Dimension = "Domaine"
	Day       Dimension = "Jour"
	Hour      Dimension = "Heure"
	Minute    Dimension = "Minute"
	IP        Dimension = "IP client"
	Class     Dimension = "Trafic"
	Path      Dimension = "URI sans GET"
	URI       Dimension = "URI avec GET"
	Status    Dimension = "Code HTTP"
	Family    Dimension = "Famille HTTP"
	Method    Dimension = "Méthode"
	Agent     Dimension = "User-Agent"
	Referer   Dimension = "Référent"
	Latency   Dimension = "Latence"
	Volume    Dimension = "Taille réponse"
	Reason    Dimension = "Motif du trafic"
	Protocol  Dimension = "Protocole"
	MIME      Dimension = "Type de contenu"
	Host      Dimension = "Hôte original"
	Remote    Dimension = "IP distante"
	File      Dimension = "Fichier"
	Received  Dimension = "Reçus (o)"
	Sent      Dimension = "Envoyés (o)"
	Duration  Dimension = "Durée"
	Timestamp Dimension = "Horodatage"
	Accept    Dimension = "Accept"
	Fetch     Dimension = "Sec-Fetch-Mode"
)

var Dimensions = []Dimension{Day, Hour, Minute, Domain, IP, Class, Path, URI, Status, Family, Method, Agent, Referer, Latency, Volume, Reason, Protocol, MIME, Host, Remote, File, Received, Sent, Duration, Timestamp, Accept, Fetch}

func (d Dimension) Value(e *logs.Entry) string {
	switch d {
	case Domain:
		return e.Domain
	case Day:
		return e.At.Format("2006-01-02")
	case Hour:
		return e.At.Format("2006-01-02 15h -0700")
	case Minute:
		return e.At.Format("2006-01-02 15:04 -0700")
	case Timestamp:
		return e.At.Format("2006-01-02 15:04:05.000000000 -0700")
	case IP:
		return e.IP
	case Class:
		return e.Class
	case Reason:
		return e.Reason
	case Path:
		return e.Path
	case URI:
		return e.URI
	case Status:
		return strconv.Itoa(e.Status)
	case Family:
		return strconv.Itoa(e.Status/100) + "xx"
	case Method:
		return e.Method
	case Agent:
		return e.Agent
	case Referer:
		return e.Referer
	case Protocol:
		return e.Protocol
	case MIME:
		return e.ContentType
	case Host:
		return e.Host
	case Remote:
		return e.RemoteIP
	case File:
		return e.File
	case Received:
		return strconv.FormatInt(e.Received, 10)
	case Sent:
		return strconv.FormatInt(e.Sent, 10)
	case Duration:
		return e.Duration.String()
	case Accept:
		return e.Accept
	case Fetch:
		return e.Fetch
	case Latency:
		switch {
		case e.Duration < 10*time.Millisecond:
			return "< 10 ms"
		case e.Duration < 100*time.Millisecond:
			return "10 – <100 ms"
		case e.Duration < time.Second:
			return "100 – <1000 ms"
		default:
			return "≥ 1 s"
		}
	case Volume:
		switch {
		case e.Sent < 1024:
			return "< 1 Kio"
		case e.Sent < 102400:
			return "1 – <100 Kio"
		case e.Sent < 1048576:
			return "100 – <1024 Kio"
		default:
			return "≥ 1 Mio"
		}
	}
	if pointer, ok := strings.CutPrefix(string(d), jsonPrefix); ok {
		return jsonValue(e.Raw, pointer)
	}
	return ""
}
func (d Dimension) IsJSON() bool { return strings.HasPrefix(string(d), jsonPrefix) }

func (d Dimension) Compare(a, b *logs.Entry) int {
	switch d {
	case Timestamp:
		return a.At.Compare(b.At)
	case Duration, Latency:
		return cmp.Compare(a.Duration, b.Duration)
	case Sent, Volume:
		return cmp.Compare(a.Sent, b.Sent)
	case Received:
		return cmp.Compare(a.Received, b.Received)
	case Status:
		return cmp.Compare(a.Status, b.Status)
	}
	return cmp.Compare(d.Value(a), d.Value(b))
}
