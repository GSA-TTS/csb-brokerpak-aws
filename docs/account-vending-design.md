---
title: 'Draft AWS account-vending broker contract'
description: 'Disabled-by-default design for asynchronous governed AWS account creation'
status: 'draft'
tier: 2
last_updated: '2026-10-28'
nist_controls: ['AC-3', 'AC-6', 'AU-12', 'CM-5', 'CM-8', 'SI-10']
---

# AWS account vending

Tracking: https://github.com/GSA-TTS/cloud-sandbox/issues/85
Stacked base: `b7681f2f3ff9e65291828536b2cfe16826df38c4`.
This draft does not register a catalog service or create cloud resources. The
uncommitted Kubernetes fixes in the original checkout are not in this base.

## Authorization gates

Operator STS authentication was expired at the last check. Organization,
management/delegated account, target OU, account factory and approved contact-email
source are unset. No account-vending permission is verified. A Kubernetes runtime
identity must not receive management-account privileges to make this draft work.

Choose Organizations direct vending or an approved Control Tower/account factory
in an ADR before implementation. For direct vending, review permissions including
CreateAccount, DescribeCreateAccountStatus, account/parent discovery, approved OU
placement and tagging; verify exact action/resource boundaries against current
provider documentation. Billing/SCP/bootstrap workflows remain operator-owned.

## Proposed OSBAPI contract

- Offering `csb-aws-account`, plan `governed-sandbox`; allocate stable UUIDs only
  when the contract is approved. Provisioning is gated off by default.
- Provision accepts validated name, owning group reference, approval reference and
  lease request. OU, billing and account contact source are operator configuration,
  not arbitrary tenant overrides. Do not log account-contact email values.
- Require accepts_incomplete for asynchronous creation. Persist instance/request
  fingerprint and provider create-request ID before polling; return an opaque
  operation handle. Do not spawn duplicate accounts on retries or restart.
- Poll authoritative provider state; unknown operation returns the applicable
  OSBAPI error, never succeeded. Match handles to instance and operation type.
- Bind is initially unsupported until an approved delegated-access model exists.
  Never return root/admin credentials. An eventual binding may expose metadata and
  an approved short-lived role/session recipe with independent authorization.
- Unbind revokes only binding delegation. Update may renew leases only under the
  authoritative versioned policy; never trigger account replacement.

## Teardown and lease safety

AWS account closure is not immediate destroy or safe reuse. Resource reclamation,
quarantine, retention and billing closure need separate approval and state. Do not
remove the CF/Terraform record merely because a lease expires. Keep explicit
blocked/closing states until provider evidence satisfies the approved contract.
TTL automation must not automatically close organizational accounts.

## Implementation increments

1. ADR and operator-approved scope/permissions; record missing gates privately.
2. Stable catalog/schema and disabled-by-default dispatch plus negative tests.
3. Durable request state and provider adapter with idempotent failure/retry tests.
4. Delegation/guardrail/bootstrap contract, approval evidence and budget checks.
5. Gated synthetic live create and separately approved teardown/billing evidence.

Tests must cover duplicate requests, conflicting fingerprints, orphan create IDs,
restart, pending/failed provider operations, missing auth, invalid OU/config,
partial guardrail failure, unknown operation and closure delays. Mocked tests are
not live evidence. Human review and explicit billing actions are required.

AI-assisted design: GPT 6.1 Sol/OpenCode. No implementation or authorization claim.

## Executable contract probe

## HCL provisioning increment

The provisioning implementation is now `terraform/account/provision/` using
`aws_organizations_account` and AWS provider 6.49.0. `aws-account.yml` is registered
in this branch's brokerpak manifest. CSB owns asynchronous execution and state;
the earlier Go probe is not the provisioning adapter. Required operator fields
are mapped to `tenancy.*` config, including an allowed management-account ID.

Creation fails closed when `TENANCY_LIVE_ENABLED` is unset or false. The resource
has prevent_destroy and close_on_deletion=false: do not assume cf delete-service
can close or remove the account. The empty bind template creates no identity and
CSB returns provision metadata, not administrator credentials. The service is
draft and has not been deployed or live-provisioned. Contact configuration is an
actual email for this increment; opaque source-reference resolution is not added.

Run `mise exec -- tofu test` from the provision module for mocked plan checks.
Provider signatures and lock selections are reviewed during init. Local OpenTofu
is 1.13.2; brokerpak bundled version remains 1.11.8 pending compatibility review.

### Earlier probe

`go test -race ./tools/tenancycontract` tests a provider-free request/scope validator.
`Provision` always returns an error, including `ErrLiveDisabled` for valid input.
This package is not registered in broker dispatch and has no provider adapter or
operation store; it is not an OSBAPI endpoint or a functioning vending service.
Scope syntax validation does not verify permission or approval authenticity.
