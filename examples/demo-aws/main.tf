# examples/demo-aws/main.tf

terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 4.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.4"
    }
  }
}

provider "aws" {
  region = "us-east-1" # Feel free to change this
}

# S3 bucket names must be globally unique. This creates a random suffix.
resource "random_pet" "bucket_suffix" {
  length = 2
}

# The S3 bucket resource we will monitor for drift.
resource "aws_s3_bucket" "demo_bucket" {
  # The bucket name combines a prefix with the random suffix.
  bucket = "terrawatch-demo-${random_pet.bucket_suffix.id}"

  tags = {
    Name        = "TerraWatch Demo"
    ManagedBy   = "Terraform"
    Environment = "Test"
  }
}

output "bucket_name" {
  value = aws_s3_bucket.demo_bucket.bucket
}