package dhtdns

import (
	"crypto/rand"
	"fmt"

	"github.com/ipfs/boxo/ipns"
	ic "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
)

type Entry struct {
	AA   []string `json:"AA,omitempty"`
	AAAA []string `json:"AAAA,omitempty"`
}

type Zone struct {
	Domain     string `json:"domain"`
	Version    uint64 `json:"version"`
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
	TTL        uint32
	Entries    map[string]Entry `json:"entries"`
}

var tldSuffix = "dht"

func NewZone() (*Zone, error) {

	privKey, pubKey, err := ic.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("can't generate ED25519 keypair: %w", err)
	}

	privKeyBytes, err := ic.MarshalPrivateKey(privKey)

	if err != nil {
		return nil, fmt.Errorf("can't marshall private key: %w", err)
	}

	pubKeyBytes, err := ic.MarshalPublicKey(pubKey)

	if err != nil {
		return nil, fmt.Errorf("can't marshall public key: %w", err)
	}

	pid, err := peer.IDFromPublicKey(pubKey)

	if err != nil {
		return nil, fmt.Errorf("IDFromPrivateKey error: %w", err)
	}

	ipnsName := ipns.NameFromPeer(pid)

	zone := Zone{
		Version:    1,
		TTL:        3600,
		Domain:     fmt.Sprintf("%s.%s", ipnsName, tldSuffix),
		Entries:    map[string]Entry{"@": Entry{AA: []string{"127.0.0.1"}}},
		PrivateKey: ic.ConfigEncodeKey(privKeyBytes),
		PublicKey:  ic.ConfigEncodeKey(pubKeyBytes),
	}

	return &zone, nil

}
