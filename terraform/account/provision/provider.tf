provider "aws" {
  region              = "us-east-1"
  allowed_account_ids = [var.management_account_id]
}
