# cloudflare-ddns

Update existing Cloudflare DNS-only A records from a router's WAN address or an external IPv4 service. The image contains a static Go binary and CA certificates. It runs as UID 65532 on Linux amd64 and arm64.

## Check the address first

From a checkout, run these commands without a Cloudflare token. Replace the example address with your router's UPnP IGD device description URL.

```sh
docker build -t cloudflare-ddns .
docker run --rm \
  -e IGD_URL=http://192.168.1.1:49000/igddesc.xml cloudflare-ddns -check-ip
docker run --rm cloudflare-ddns -check-ip
```

With `IGD_URL` set, the updater uses only UPnP by default. Without it, the updater uses external services. Set `IP_SOURCE` to override this behavior.

| IP_SOURCE (optional) | Behavior |
| --- | --- |
| upnp | Read the router's public IPv4. Skip the update if the router is unreachable or returns an unusable address. |
| external | Query api4.ipify.org over HTTPS, then ipinfo.io/ip if needed. |
| upnp-fallback | Try the router first, then the external services. |

**For dual WAN, use `upnp` for a record tied to a specific uplink.** External services see the container's outbound address. During failover that may be another ISP or a VPN.

The router modes require `IGD_URL`. The client reads the device description and calls GetExternalIPAddress on WANIPConnection v1/v2 or WANPPPConnection v1. The control URL must use the same hostname and scheme. There is no multicast discovery or port mapping. Only use a trusted LAN.

## Run with Docker Compose

Create a single DNS-only A record for each name in the same zone. Create a Cloudflare API token with DNS Edit restricted to that zone. Set the two Cloudflare variables in your deployment environment.

```yaml
services:
  ddns:
    image: ghcr.io/dasultras/cloudflare-ddns:latest
    restart: unless-stopped
    read_only: true
    tmpfs:
      - /tmp:uid=65532,gid=65532,mode=0700
    cap_drop: [ALL]
    environment:
      IGD_URL: http://192.168.1.1:49000/igddesc.xml
      CLOUDFLARE_ZONE_ID: ${CLOUDFLARE_ZONE_ID:?}
      CLOUDFLARE_API_TOKEN: ${CLOUDFLARE_API_TOKEN:?}
      DOMAINS: vpn.example.com
      INTERVAL: 60s
```

Separate multiple names with commas. The interval defaults to one minute and accepts Go durations from 30s to 24h. The first check runs immediately.

Each cycle reads the current DNS values. Only changed addresses trigger a PATCH. The updater leaves missing, ambiguous or proxied records alone and logs errors as JSON. It never creates or deletes records. The health check requires a successful sync of every name within three intervals. A matching record counts as success.

## Development

Run `go test ./...` and `go vet ./...`. Tests use local HTTP servers. Pushes to main publish images tagged `latest` and `sha-<full commit SHA>`.

Inspired by [oznu/docker-cloudflare-ddns](https://github.com/oznu/docker-cloudflare-ddns).
