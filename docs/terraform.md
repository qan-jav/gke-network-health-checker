# Terraform Notes

Terraform builds cloud infrastructure from code. Terraform reads all `.tf` files
in a folder together. Splitting them into files is only for tidiness.

## The files
| File | What it does |
|---|---|
| `variables.tf` | The inputs (project, region, zone). Change them once, used everywhere |
| `main.tf` | Versions, and how to connect to Google Cloud. No resources |
| `network.tf` | VPC, subnet, firewall |
| `gke.tf` | Kubernetes cluster + node |
| `outputs.tf` | Info printed after apply |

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

## Syntax
```hcl
resource "TYPE" "NAME" {                       # creates a real thing
  name    = "my-vpc"                           # text always in quotes
  region  = var.region                         # a variable
  network = google_compute_network.main.id     # another resource: TYPE.NAME.id
  ports   = ["22"]                             # a list
}
```

## Commands
| Command | What it does | Costs money |
|---|---|---|
| `terraform init` | Downloads the provider. Run first | No |
| `terraform fmt` | Tidies the formatting | No |
| `terraform validate` | Checks the syntax | No |
| `terraform plan` | Shows what WOULD happen | No |
| `terraform apply` | Creates it for real | Yes |
| `terraform output` | Shows the outputs | No |
| `terraform state list` | Lists what Terraform manages | No |
| `terraform destroy` | Deletes everything | Stops the cost |

Flow: `init -> fmt -> validate -> plan -> apply -> destroy`

Plan symbols: `+` create, `~` change, `-` delete

## Git
- Commit: `.tf` files, `.terraform.lock.hcl`
- Never commit: `.terraform/`, `*.tfstate`, `*.tfvars` (state can hold secrets)
