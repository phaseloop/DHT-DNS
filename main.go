package dhtdns

import (
	"errors"
	"fmt"
	"net/http"
)

//struct {

//} IPDNSEntry;

type IPDNSResolver struct {
	IPFSGateways []string
}

func (r *IPDNSResolver) resolveIPDNSDomain(ipdnsDomain string) error {

	return nil

}

func (r *IPDNSResolver) resolveIPNS(ipns string) (string, error) {

	if len(r.IPFSGateways) == 0 {
		return "", errors.New("No configured IPFS gateways")
	}

	gw := r.IPFSGateways[0]

	queryURL := fmt.Sprintf("https://%s/ipns/%s", gw, ipns)

	resp, err := http.Get(queryURL)

	if err != nil {
		return "", fmt.Errorf("error querying IPNS: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error querying IPNS. Gateway status code: %d", resp.StatusCode)
	}

	return "", nil

}
