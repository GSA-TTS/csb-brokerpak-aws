output "account_id" { value = aws_organizations_account.account.id }
output "account_name" { value = aws_organizations_account.account.name }
output "parent_ou" { value = var.parent_ou }
output "lifecycle_policy" { value = "operator-managed-retention; automatic account closure and removal disabled" }
