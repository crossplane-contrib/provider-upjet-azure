#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Remove every Managed HSM data plane resource before the Managed HSM. Role
# assignments, role definitions and key rotation policies are served by the
# HSM itself: once it is gone, the Terraform provider can no longer read them
# and they never finish deleting.
# Keys go first because deleting them needs the provider identity's role
# assignments, and role assignments go before the role definitions they use.
${KUBECTL} delete managedhardwaresecuritymodulekeyrotationpolicy.keyvault.azure.upbound.io --all --timeout=10m
${KUBECTL} delete managedhardwaresecuritymodulekey.keyvault.azure.upbound.io --all --timeout=10m
${KUBECTL} delete managedhardwaresecuritymoduleroleassignment.keyvault.azure.upbound.io --all --timeout=10m
${KUBECTL} delete managedhardwaresecuritymoduleroledefinition.keyvault.azure.upbound.io --all --timeout=10m
