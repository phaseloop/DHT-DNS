# DHT-DNS - Distributed and censorship resistant DNS system

## TL;DR

DHT-DNS allows you to create and manage trusted domain names based on IPFS (InterPlanetary File System) which uses DHT (Distributed Hash Table) for lookups - in particular its IPNS subsystem.

https://docs.ipfs.tech/concepts/what-is-ipfs/
https://docs.ipfs.tech/concepts/ipns/#how-ipns-works

Special data structure kept and distributed inside IPNS entries metadata allow to resolve IPNS names to IP addresses just like normal DNS. IPNS entries are based on owner's public key and only owner of the corresponding private key can create and update entries.

Anyone can publish and manage unlimited numbers of DHT-DNS domains with sole ownership of them.

IPNS entries have format like `k51qzi5uqu5dh6z6q1sig3xapbxjsi58yteih8yup3d1ftvmjn5w0z9e1vebri` and DHT-DNS utilizes custom, non public TLD `dht` - therefore `k51qzi5uqu5dh6z6q1sig3xapbxjsi58yteih8yup3d1ftvmjn5w0z9e1vebri.dht` can be a valid domain name resolving to an IP address.

This naming is somewhat similar in user experience and function to TOR `.onion` domains.

To resolve this non-public TLD - DNS resolver or web proxy needs to support it and route requests accordingly. Hosting own IPFS node participating in DHT is not needed - public IPFS gateways like `ipfs.io` can be used.


## Zone file

Similar to regular DNS systems, you prepare a domain zone file. That zone file later gets converted to IPNS record published on DHT network. Clients then retrieve those records and use zone information for name resolving.

While usually IPNS record point to a file (CID) on the IPFS network, we can leverage record's metadata to keep and retrieve zone information. Record limit is 10 kB which is more than enough for most use cases (zone can support in the future recursive delegation to other IPNS records).

Zone file format (JSON):

```
{
    "privKey": "CAESQHmOaEQXY8ss9qVPb8BYYXh4u2xVks92t1pDpNr1ydjwKI36CX25FEjL63U8I1+GtHQOhbb99FtokPUAAYcldg4=",
    "pubKey": "",
    "domain": ""
    "ttl": 3600,
    version: 1,

    "entries": {
        "@": {
            "AA": [],
            "AAAA": []
        }

        "ftp": {
            "AA": []
        } 
    }
}

```

Fields:
* privKey:
* pubKey:
* domain: IPNS name derived from pubKey and used as DHT-DNS domain name (part that comes before `.dht` TLD)
* version: zone version, similar to DNS zone serial number. Each update to file must increment version.
You can use YYYYMMDDss (date + sequence) format as in classic DNS zones.

Entries format:

* `@` - entry that points to the root of the domain (specified in `domain` field)
* `ftp` subdomain entry - host `ftp.k51qzi5uqu5dh6z6q1sig3xapbxjsi58yteih8yup3d1ftvmjn5w0z9e1vebri.dht` will resolve to specified IP addresses. 