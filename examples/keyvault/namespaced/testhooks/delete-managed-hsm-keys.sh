#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Remove the Managed HSM keys and their rotation policies before the provider
# identity's own role assignments. Deleting a key needs the Managed HSM Crypto
# User role and purging it needs Managed HSM Crypto Officer. If the assignments
# are deleted in parallel, the provider loses that access and the keys never
# finish deleting.
${KUBECTL} delete managedhardwaresecuritymodulekeyrotationpolicy.keyvault.azure.m.upbound.io --all --all-namespaces --timeout=10m
${KUBECTL} delete managedhardwaresecuritymodulekey.keyvault.azure.m.upbound.io --all --all-namespaces --timeout=10m
