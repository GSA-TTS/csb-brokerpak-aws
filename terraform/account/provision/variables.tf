variable "account_name" {
  type = string
  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,38}[a-z0-9]$", var.account_name))
    error_message = "account_name must be a lowercase DNS-safe name with 3-40 characters."
  }
}
variable "contact_email" {
  type      = string
  sensitive = true
  validation {
    condition     = length(var.contact_email) >= 6 && length(var.contact_email) <= 64 && can(regex("^[a-zA-Z0-9_+-][a-zA-Z0-9_.+-]*@[a-zA-Z0-9][a-zA-Z0-9.-]*\\.[a-zA-Z]{2,}$", var.contact_email))
    error_message = "An approved AWS account contact email is required."
  }
}
variable "parent_ou" {
  type = string
  validation {
    condition     = can(regex("^ou-[a-z0-9]{4,32}-[a-z0-9]{8,32}$", var.parent_ou))
    error_message = "An approved organizational unit ID is required."
  }
}
variable "management_account_id" {
  type = string
  validation {
    condition     = can(regex("^[0-9]{12}$", var.management_account_id))
    error_message = "An approved management account ID is required."
  }
}
variable "owner" {
  type = string
  validation {
    condition     = length(trimspace(var.owner)) > 0
    error_message = "owner is required."
  }
}
variable "approval_reference" {
  type = string
  validation {
    condition     = length(trimspace(var.approval_reference)) > 0
    error_message = "approval_reference is required; its authenticity must be reviewed separately."
  }
}
variable "live_enabled" {
  type    = string
  default = "false"
  validation {
    condition     = contains(["false", "true"], var.live_enabled)
    error_message = "live_enabled must be false or true."
  }
}
variable "labels" { type = map(string) }
