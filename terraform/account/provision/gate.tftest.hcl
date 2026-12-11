mock_provider "aws" {}

variables {
  account_name          = "sandbox-account"
  contact_email         = "contact@example.invalid"
  parent_ou             = "ou-abcd-abcdefgh"
  management_account_id = "123456789012"
  owner                 = "team:test"
  approval_reference    = "approval:test"
  labels                = {}
}

run "disabled_by_default" {
  command         = plan
  expect_failures = [aws_organizations_account.account]
}

run "enabled_plan_retains_account" {
  command = plan
  variables { live_enabled = "true" }
  assert {
    condition     = aws_organizations_account.account.close_on_deletion == false
    error_message = "Automatic account closure must remain disabled."
  }
}
