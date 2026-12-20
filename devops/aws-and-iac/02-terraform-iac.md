# IaC — 02: Terraform Essentials

> Define cloud infrastructure declaratively in `.tf` files so `dev`, `staging`, and `prod` stay reproducible and version-controlled.

## Minimal Terraform Config
```hcl
terraform {
  required_version = ">= 1.8"
  backend "s3" {
    bucket         = "my-org-tf-state"
    key            = "prod/api/terraform.tfstate"
    region         = "ap-south-1"
    dynamodb_table = "tf-state-locks"
    encrypt        = true
  }
}

provider "aws" {
  region = var.aws_region
}

variable "aws_region" {
  type    = string
  default = "ap-south-1"
}

resource "aws_s3_bucket" "uploads" {
  bucket = "my-app-uploads-prod"
  tags   = { Env = "prod", ManagedBy = "terraform" }
}
```

## Core Workflow
```powershell
terraform init      # download providers & configure backend
terraform fmt       # format HCL
terraform validate  # check config validity
terraform plan      # preview exact diff
terraform apply     # apply changes
terraform destroy   # tear down managed resources
```

## Best Practices
- Always store state in a **remote backend with locking** — never commit `terraform.tfstate` to Git.
- Separate state by environment and blast radius (network vs data vs app).
- Reuse **modules** and inject secrets from a secret manager.
