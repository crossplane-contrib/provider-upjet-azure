#!/usr/bin/env bash
set -aeuo pipefail

# SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
#
# SPDX-License-Identifier: CC0-1.0

# Remove WebApp first before removing AppPlan
${KUBECTL} delete functionapp.web.azure.m.upbound.io -n upbound-system --all