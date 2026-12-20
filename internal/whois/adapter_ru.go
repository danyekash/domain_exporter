package whois

import (
	"regexp"

	"github.com/domainr/whois"
)

// ruAdapter normalizes .ru whois responses so the shared parser can read the
// expiration date. .ru records expose it in a "paid-till" field, but they also
// contain a "state: REGISTERED, DELEGATED, ..." line earlier in the body that
// the generic expiry regex would otherwise mistake for a date.
type ruAdapter struct{}

func (a *ruAdapter) Prepare(req *whois.Request) error {
	return whois.DefaultAdapter.Prepare(req)
}

// nolint: gochecknoglobals
var ruPaidTillRE = regexp.MustCompile(`(?mi)^\s*paid-till:\s*(\S+)`)

func (a *ruAdapter) Text(res *whois.Response) ([]byte, error) {
	text, err := whois.DefaultAdapter.Text(res)
	if err != nil {
		return nil, err
	}

	m := ruPaidTillRE.FindSubmatch(text)
	if len(m) != 2 {
		return text, nil
	}

	out := append([]byte("paid-till: "), m[1]...)
	out = append(out, '\n')
	return append(out, text...), nil
}

func init() {
	whois.BindAdapter(&ruAdapter{}, "whois.ripn.net", "whois.tcinet.ru")
}
