// Canonical license & source-code offer metadata for AGPL-3.0-only Section 13
// ("Remote Network Interaction" / Appropriate Legal Notices).
// Operators who run a modified version over a network can point
// NEXT_PUBLIC_MYCELIS_SOURCE_URL at their published fork repository.

export const MYCELIS_COPYRIGHT = "Copyright (C) 2026 Makeintellex, LLC";
export const MYCELIS_LICENSE_SPDX = "AGPL-3.0-only";
export const MYCELIS_LICENSE_URL = "https://www.gnu.org/licenses/agpl-3.0.html";
export const MYCELIS_DEFAULT_SOURCE_URL = "https://github.com/erik-makeintellex/mycelisai";

export function getMycelisSourceUrl(): string {
    const configured = process.env.NEXT_PUBLIC_MYCELIS_SOURCE_URL?.trim();
    return configured || MYCELIS_DEFAULT_SOURCE_URL;
}
