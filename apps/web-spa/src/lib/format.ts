const UUID_EXACT_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

const UUID_EMBEDDED_RE =
  /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi;

/**
 * Formats a full UUID identifier into a compact reference like `#86F35D41`.
 * Non-UUID strings are returned unchanged so human codes (e.g. `PO-015135`) stay intact.
 */
export function formatShortRef(
  id: string | null | undefined,
  prefix = '#'
): string {
  if (!id) return '-';
  const trimmed = id.trim();
  if (!trimmed) return '-';
  if (UUID_EXACT_RE.test(trimmed)) {
    return `${prefix}${trimmed.slice(0, 8).toUpperCase()}`;
  }
  return trimmed;
}

/**
 * Replaces raw UUID substrings inside composite document refs (e.g. `SI-86f35d41-...`)
 * with their 8-character uppercase prefix.
 */
export function shortenEmbeddedUuids(value: string | null | undefined): string {
  if (!value) return '-';
  const trimmed = value.trim();
  if (!trimmed) return '-';
  return trimmed.replace(UUID_EMBEDDED_RE, (match) =>
    match.slice(0, 8).toUpperCase()
  );
}
