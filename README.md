# Cloudflare DDNS

[![Build](https://github.com/dasultras/cloudflare-ddns/actions/workflows/ci.yml/badge.svg)](https://github.com/dasultras/cloudflare-ddns/actions/workflows/ci.yml)
[![GHCR](https://img.shields.io/badge/GHCR-amd64%20%C2%B7%20arm64-24292f?logo=docker)](https://github.com/dasultras/cloudflare-ddns/pkgs/container/cloudflare-ddns)

Keep Cloudflare A records in sync with your public IPv4. Read it from a UPnP router or an external service. Only changed addresses trigger writes.

## Quick start

Create **one DNS-only A record** per hostname in the same zone. Set the zone ID and an API token with **DNS Edit** scoped to that zone.

```yaml
services:
  ddns:
    image: ghcr.io/dasultras/cloudflare-ddns:latest
    restart: unless-stopped
    read_only: true
    tmpfs: ["/tmp:uid=65532,gid=65532,mode=0700"]
    cap_drop: [ALL]
    environment:
      CLOUDFLARE_ZONE_ID: ${CLOUDFLARE_ZONE_ID:?}
      CLOUDFLARE_API_TOKEN: ${CLOUDFLARE_API_TOKEN:?}
      DOMAINS: vpn.example.com
```

Run `docker compose up -d`. Separate hostnames with commas. Checks run immediately and every minute (`INTERVAL` accepts `30s` to `24h`).

## IPv4 source

| Environment | Behavior |
| --- | --- |
| Default | Query ipify, then ipinfo.io if needed |
| `IGD_URL` | Read the router via UPnP IGD. Skip updates on failure |
| `IGD_URL` + `IP_SOURCE=upnp-fallback` | Try the router, then external services |

**Dual WAN** · Set only `IGD_URL` to keep a hostname tied to one uplink. External services see whichever connection carries the request.

Test your router's device description URL without a token or DNS changes.

```sh
docker run --rm -e IGD_URL=http://192.168.1.1:49000/igddesc.xml \
  ghcr.io/dasultras/cloudflare-ddns:latest -check-ip
```

<details>
<summary>Operations & releases</summary>

- Use a trusted LAN. The client supports WANIPConnection v1/v2 and WANPPPConnection v1. It never opens ports.
- Force a source with `IP_SOURCE=external` or `IP_SOURCE=upnp`. UPnP requires `IGD_URL`.
- Missing, duplicate and proxied records stay untouched. Check JSON logs if any name fails to sync for three intervals.
- Pushes to `main` publish `main` and `sha-<short SHA>`. Manual builds on `main` publish `dev` and `dev-<short SHA>`.
- Merge the Release Please PR for a [stable release](https://github.com/dasultras/cloudflare-ddns/releases). For example, `v1.2.3` publishes `1.2.3`, `1.2`, `1` and `latest`.

</details>

Inspired by [oznu/docker-cloudflare-ddns](https://github.com/oznu/docker-cloudflare-ddns).
