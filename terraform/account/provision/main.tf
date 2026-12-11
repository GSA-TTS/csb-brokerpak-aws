resource "aws_organizations_account" "account" {
  name                       = var.account_name
  email                      = var.contact_email
  parent_id                  = var.parent_ou
  iam_user_access_to_billing = "ALLOW"
  close_on_deletion          = false
  tags = merge(var.labels, {
    ManagedBy         = "cloud-service-broker"
    Environment       = "sandbox"
    Owner             = var.owner
    ApprovalReference = var.approval_reference
  })

  lifecycle {
    prevent_destroy = true
    precondition {
      condition     = var.live_enabled == "true"
      error_message = "Account vending is disabled until an operator approves and enables this offering."
    }
  }
}
