# Deploy File Relay

The production relay runs as the Docker Compose service `relay` on nixpi.
Connect from the Mac with `ssh infiniter@nixpi.tail6650cb.ts.net`. The
checkout is `/home/infiniter/services/file-relay` on `main`, tracking
`origin/main` at `git@github.com:nagy135/file-relay.git`.

Publish the intended revision first. On nixpi, check that the checkout is
clean and on `main`, then run these commands from the checkout:

```sh
git pull --ff-only origin main
git rev-parse HEAD
docker compose up -d --build --wait
docker compose ps
curl -fsS http://127.0.0.1:13006/healthz
```

Confirm the checkout SHA matches the published revision before rebuilding.
Check that `relay` is healthy and that the behavior being deployed works
through `https://relay.infiniter.tech` after the rebuild. To smoke-test the
download page, upload a small test file from an authorized Tailscale device to
`https://nixpi.tail6650cb.ts.net:8445/upload` with the default expiry. Verify
public POST /upload and GET /dashboard return 404. Request
the returned URL with `Accept: text/html`. Verify the page displays the
remaining duration and exact UTC expiry. Request the same URL without that
header to verify it returns the original bytes. The local port is
bound to loopback and nginx serves the public HTTPS endpoint. Preserve the
checkout's `.env` and the `relay-data` volume, which holds active uploads.
