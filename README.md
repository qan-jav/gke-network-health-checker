# GKE Network Health Checker

A small Go service that checks if websites are reachable and healthy at four network layers: DNS, TCP, TLS and HTTP. It runs the checks every 30 seconds and exposes the results as Prometheus metrics.

I built it to learn Go, Google Cloud and GKE, and to get better at networking. I ran it locally on k3d first, then on a GKE cluster that I created with Terraform.

## What it checks

For each site (google.com, github.com and seb.se):

| Check | Question it answers |
|---|---|
| DNS | Does the name resolve, and how long does it take? |
| TCP | Can I open a connection to port 443, and how fast? |
| TLS | Is the certificate valid, and how many days until it expires? |
| HTTP | What status code comes back, and how long does the response take? |

The checks run in that order because that is the order of a real connection. If one step fails for a site, the rest are skipped for that site and the error is logged.

## Endpoints

The service listens on port 8080.

- `/metrics` returns the results in Prometheus format
- `/healthz` returns `OK` and is used by the Kubernetes liveness and readiness probes

## Metrics

All metrics are gauges with a `target` label, for example `dns_duration_seconds{target="seb.se"}`.

| Metric | Meaning |
|---|---|
| `dns_duration_seconds` | Time for the DNS lookup |
| `tcp_duration_seconds` | Time for the TCP handshake |
| `tls_duration_seconds` | Time for the TLS handshake |
| `tls_cert_days_left` | Days until the certificate expires |
| `http_duration_seconds` | Time for the HTTP request |
| `http_status_code` | HTTP status code of the response |

## Architecture

```mermaid
flowchart LR
    A[Go service] --> B[Docker image]
    B --> C[GHCR, public image]
    C --> D[GKE cluster]
    subgraph GCP[Google Cloud, created with Terraform]
        subgraph VPC[VPC: health-checker-vpc]
            subgraph SUB[Subnet 10.10.0.0/24, europe-north1]
                D
            end
            F[Firewall: SSH only from IAP 35.235.240.0/20]
        end
    end
```

## Tech stack

- Go standard library (`net`, `crypto/tls`, `net/http`) and the Prometheus Go client
- Docker multi-stage build with a distroless, non-root final image (about 27 MB)
- Kubernetes: Deployment and Service, plain YAML
- Terraform with the Google provider
- GKE: one zonal Standard cluster with one `e2-medium` node
- GitHub Container Registry for the image

## Project structure

```
.
├── main.go              # starts the checks loop and the web server
├── checks/              # dns.go, tcp.go, tls.go, http.go
├── Dockerfile
├── k8s/                 # deployment.yml, service.yml
├── terraform/           # main.tf, variable.tf, network.tf, gke.tf, output.tf
└── docs/                # learning notes and screenshots
```

## How to run it

### Locally

```bash
go run .
curl -s localhost:8080/metrics | grep tls_cert
```

### With Docker

```bash
docker build -t gke-network-health-checker:dev .
docker run --rm -p 8080:8080 gke-network-health-checker:dev
```

### On k3d

```bash
k3d cluster create health-checker
k3d image import gke-network-health-checker:dev -c health-checker
kubectl apply -f k8s/
kubectl port-forward svc/health-checker 8080:8080
```

For k3d, set the image in `k8s/deployment.yml` back to `gke-network-health-checker:dev`.

### On GKE

You need a Google Cloud project with the Compute Engine and Kubernetes Engine APIs enabled.

```bash
cd terraform
echo 'project_id = "your-project-id"' > terraform.tfvars
terraform init
terraform plan
terraform apply

gcloud container clusters get-credentials health-checker-cluster --zone europe-north1-b
cd ..
kubectl apply -f k8s/
kubectl port-forward svc/health-checker 8080:8080
```

When you are done:

```bash
cd terraform
terraform destroy
```

## Infrastructure

| Resource | Setting | Why |
|---|---|---|
| VPC | `auto_create_subnetworks = false` | One subnet where I need it, instead of one in every region |
| Subnet | `10.10.0.0/24` in `europe-north1` | Closest region to Stockholm |
| Firewall | SSH (tcp 22) only from `35.235.240.0/20` | Only Google IAP can reach port 22, not the whole internet |
| GKE cluster | Zonal, `europe-north1-b` | The GKE free tier covers the management fee for one zonal cluster |
| GKE cluster | `deletion_protection = false` | Otherwise `terraform destroy` fails and the cluster keeps running |
| Node pool | 1 x `e2-medium`, 20 GB `pd-standard` disk | Small and cheap, enough for this service |

The pod runs as user 65532 (non-root) with a read-only root filesystem and no privilege escalation.

## Screenshots

Terraform apply:

![Terraform apply](docs/screenshots/01-terraform-apply.png)

My VPC next to the default network. Mine has one subnet and is in custom mode:

![VPC networks](docs/screenshots/02-vpc-networks.png)

The subnet, with the secondary range GKE created for pods:

![Subnet](docs/screenshots/03-subnet.png)

Firewall rules. The default network allows SSH from `0.0.0.0/0`. My VPC only allows it from IAP:

![Firewall](docs/screenshots/04-firewall.png)

The GKE cluster:

![GKE cluster](docs/screenshots/05-gke-cluster.png)

The node, pod and Service on GKE:

![Pods on GKE](docs/screenshots/06-gke-nodes-pods-svc.png)

Metrics served from the pod on GKE:

![Metrics on GKE](docs/screenshots/07-gke-metrics.png)

## Problems I solved

**GKE cluster creation hung for 40 minutes.** The node VM was never created. In the Compute Engine operations I found repeated HTTP 503 errors, and the error detail was `ZONE_RESOURCE_POOL_EXHAUSTED`: Google had no free `e2-medium` capacity in `europe-north1-a`. I destroyed the half-built cluster and changed the zone to `europe-north1-b` in `terraform.tfvars`. The second apply worked in about 12 minutes.

**The pod failed with `CreateContainerConfigError`.** I had set `runAsNonRoot: true`, but the distroless image sets its user as a name (`nonroot`). Kubernetes needs a numeric UID to verify that a user is not root. Setting `runAsUser: 65532` fixed it.

**`ErrImagePull` on k3d.** The image only existed on my laptop, and Kubernetes tried to pull it from Docker Hub. I imported it with `k3d image import` and set `imagePullPolicy: IfNotPresent`. For GKE I pushed the image to GHCR and made it public.

**The TLS check would not work with a `scratch` image.** `scratch` has no CA certificates, so Go cannot verify any certificate. I used `distroless/static`, which includes them but has no shell.

**A metric showed the wrong data.** The TCP gauge was set with the DNS duration by mistake. It compiled, because the variable existed. I caught it because the TCP and DNS numbers were identical.

## Things I noticed in the data

- DNS was about twice as slow inside a k3d pod as on my laptop. Kubernetes sets `ndots:5` in pods, so a short name like `seb.se` is first tried with the cluster search domains before the real lookup.
- From GKE, the TCP handshake to seb.se took about 4 ms, compared to about 35 ms from my home network. The IP for seb.se is in a Google Cloud range, so from inside Google's network the connection barely leaves it.
- google.com returned up to ten different IP addresses between runs. GitHub returned a different IP from GKE than from my laptop.

## Cost

I kept this free. Days 1 and 2 ran only on my laptop. On day 3 I used the Google Cloud free trial credits, set a budget alert first, and ran `terraform destroy` the same evening. Afterwards I checked with `gcloud` that no clusters, VMs, disks, addresses or extra firewall rules were left.

## What I would improve

- Run the checks for all sites in parallel. Right now one slow site delays the others.
- Use `time.Ticker` so the interval is exactly 30 seconds. Right now it is 30 seconds plus the time the checks take.
- Connect TCP and TLS to the IP from the DNS check, so their times do not include another lookup.
- Add a `check_success` metric. When a check fails, the old gauge value stays, which can be misleading.
- Read the list of sites from a ConfigMap instead of hard-coding it.
- Add Go tests and a GitHub Actions pipeline.
- For production I would make the nodes private (no public IP) and add Cloud NAT.