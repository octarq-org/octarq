# Octarq demo profile

This demo runs one local container with the official Links, Mail and DNS plugins.
The dashboard is not empty. The menus show Links, Mail and DNS.

This demo is for evaluation only. Do not use it for production. The admin password is public. The database is a local SQLite file in a Docker volume. The demo has no TLS, no backups and no email delivery.

## Start

    docker compose -f docker-compose.demo.yml up --build

Wait until the container health check passes. Open <http://localhost:18080/admin/>.

Demo login:

- User: `admin`
- Password: `octarq-demo-admin`

Set a different password with `OCTARQ_DEMO_PASSWORD`. Use 12 characters or more.

Change the host port with `OCTARQ_DEMO_PORT`. Set `OCTARQ_DEMO_VERSION` to show a version in the dashboard footer.

If Go module downloads fail, set `OCTARQ_DEMO_GOPROXY`. For example: `OCTARQ_DEMO_GOPROXY=https://goproxy.cn,direct`.

## Seed demo data

The server starts empty. Run the seed script to add visible demo data:

    deploy/demo/seed.sh

The script needs `curl` and `python3`. It creates:

- One DNS provider account and one domain: `demo.example.com`
- One mailbox: `hello@demo.example.com`
- One short link: `/octarq-demo`
- One vault item: `Demo API token`

The script uses the public HTTP API. It does not write to the database.

Run the script more than once. It skips the existing domain, mailbox and link. It updates the vault item and saves a new version.

Point it at another address with `OCTARQ_DEMO_URL`.

## Reset

Stop the container and delete the demo data:

    docker compose -f docker-compose.demo.yml down -v

Start again with `docker compose -f docker-compose.demo.yml up --build`.

## Change the plugin list

The image builds the dashboard and the server with a plugin list. The default is Links, Mail and DNS. To use another list, edit the `OCTARQ_PLUGINS` default in `deploy/Dockerfile.demo`.

## What the demo shows

- DNS domains and provider accounts
- Mailboxes
- Short links with click analytics
- The credential vault

DNS records do not resolve in this demo. The demo provider account has no live credentials. The DNS, Mail and Links plugins show their data and their screens.

## Limits

- No outbound email.
- No DNS zone sync with Cloudflare or DNSPod without credentials.
- The demo image is not published. Docker builds it on your machine.

For a real deployment, read `deploy/UPGRADE.md`.
