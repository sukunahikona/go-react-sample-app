terraform {
  required_version = "~> 1.14"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  # This stack creates the remote state bucket itself, so it has nowhere
  # to store its own state remotely yet. Its state stays local; apply it
  # once and keep the resulting terraform.tfstate somewhere safe.
}

provider "aws" {
  region = var.aws_region
}
