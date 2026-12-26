# Terraform Notes

Terraform builds cloud infrastructure from code. Terraform reads all `.tf` files
in a folder together. Splitting them into files is only for tidiness.

## The idea in one table
| Files | Role |
|---|---|
| `variables.tf` | What goes in |
| `main.tf` | How to connect (provider + versions) |
| `network.tf`, `gke.tf` | What gets built |
| `outputs.tf` | What comes out |

## variables.tf
```hcl
variable "region" {
  description = "Region for all resources"
  type        = string
  default     = "europe-north1"
}
```
- Use it elsewhere as `var.region`
- No `default` = Terraform asks for a value

## main.tf
```hcl
terraform {
  required_version = ">= 1.5"            # Terraform's own version
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"                 # provider version: any 7.x, not 8
    }
  }
}

provider "google" {                      # HOW to connect (a setting, not a resource)
  project = var.project_id
  region  = var.region
}
```

## network.tf
| Part | What it is |
|---|---|
| VPC (`google_compute_network`) | My private network |
| Subnet (`google_compute_subnetwork`) | An IP range inside the VPC, in one region |
| Firewall (`google_compute_firewall`) | Who may connect, on which port |
| `10.10.0.0/24` | The subnet's size: 256 addresses |
| `auto_create_subnetworks = false` | I make my own subnet, not one in every region |
| `35.235.240.0/20` | Google IAP: checks identity before SSH. Safer than `0.0.0.0/0` |

## gke.tf
| Part | What it is |
|---|---|
| Cluster (`google_container_cluster`) | The Kubernetes control plane, managed by Google |
| Node pool (`google_container_node_pool`) | The VMs where my pods actually run |

| Setting | Why |
|---|---|
| `location = var.zone` | Zonal cluster: one zone, and the management fee is free |
| `network`, `subnetwork` | Puts the cluster inside my VPC and subnet |
| `remove_default_node_pool = true` | Deletes Google's default pool, so I manage my own |
| `initial_node_count = 1` | Needed to create the cluster, then removed with the default pool |
| `deletion_protection = false` | Default is `true`, and then `destroy` fails and the cluster keeps costing |
| `ip_allocation_policy {}` | VPC-native: pods get real IPs from the VPC |
| `node_count = 1` | One node is enough for this project |
| `machine_type = "e2-medium"` | Small and cheap. Smaller ones are too tight for GKE system pods |
| `disk_size_gb = 20` | Default is 100 GB, not needed |
| `disk_type = "pd-standard"` | Cheapest disk type |

## outputs.tf
```hcl
output "cluster_name" {
  value = google_container_cluster.main.name
}
```
- Printed after `apply`, or later with `terraform output`
- I use the name and zone to connect kubectl to the cluster

## Syntax
```hcl
resource "TYPE" "NAME" {                       # creates a real thing
  name    = "my-vpc"                           # text always in quotes
  region  = var.region                         # a variable
  network = google_compute_network.main.id     # another resource: TYPE.NAME.id
  ports   = ["22"]                             # a list
}
```
- Reference pattern: `TYPE.NAME.ATTRIBUTE`, e.g. `google_container_cluster.main.name`

## Commands
| Command | What it does | Costs money |
|---|---|---|
| `terraform init` | Downloads the provider. Run first | No |
| `terraform fmt` | Tidies the formatting | No |
| `terraform validate` | Checks the syntax (not if I point to the wrong resource) | No |
| `terraform plan` | Shows what WOULD happen | No |
| `terraform apply` | Creates it for real | Yes |
| `terraform output` | Shows the outputs | No |
| `terraform state list` | Lists what Terraform manages | No |
| `terraform destroy` | Deletes everything | Stops the cost |

Flow: `init -> fmt -> validate -> plan -> apply -> destroy`

Plan symbols: `+` create, `~` change, `-` delete

## Where to find the values
- Terraform Registry: each resource's example, every argument and its default
- Google Cloud docs: pricing, machine types, IAP ranges
- `terraform plan`: shows every value and default before anything is created

## Git
- Commit: `.tf` files, `.terraform.lock.hcl`
- Never commit: `.terraform/`, `*.tfstate`, `*.tfvars` (state can hold secrets)