/**
 * speciesDisplayNames.svelte.ts
 *
 * Custom species display names (realtime.species.config displayName).
 *
 * The backend resolves each config key (a common or scientific name) to the
 * scientific names it covers and serves the result from
 * GET /api/v2/species/display-names, keyed by lower-cased scientific name and
 * including taxonomic aliases. This store holds that map so
 * localizeSpeciesName() can show the custom name wherever a species is named.
 *
 * Display only: common names sent back to the API, searches and filters are
 * unaffected.
 *
 * The map is fetched once at startup (App.svelte) and again whenever the saved
 * species config's display names change (refetchOnDisplayNameChange), so a
 * rename made in settings shows up without a reload.
 */

import { api } from '$lib/utils/api';
import { getLogger } from '$lib/utils/logger';
import type { SpeciesConfig } from '$lib/stores/settings';
import type { Readable } from 'svelte/store';

const logger = getLogger('speciesDisplayNames');

/** Endpoint serving the lower-cased scientific name -> display name map. */
export const SPECIES_DISPLAY_NAMES_ENDPOINT = '/api/v2/species/display-names';

/** lower-cased scientific name -> custom display name */
let displayNames = $state<ReadonlyMap<string, string>>(new Map());

/** Monotonic counter so a slow, superseded fetch cannot overwrite a newer one. */
let fetchSeq = 0;

/** Build the lookup map from the endpoint payload, ignoring malformed entries. */
function toMap(payload: unknown): Map<string, string> {
  const map = new Map<string, string>();
  if (payload === null || typeof payload !== 'object' || Array.isArray(payload)) return map;
  for (const [sci, name] of Object.entries(payload)) {
    if (typeof name === 'string' && name.trim() !== '') {
      map.set(sci.toLowerCase(), name);
    }
  }
  return map;
}

/**
 * Fetch the display-name map from the server. Failures (for example a private
 * station before login) keep the current map and are logged at debug level:
 * names then fall back to the common name.
 */
export async function loadSpeciesDisplayNames(): Promise<void> {
  const seq = ++fetchSeq;
  try {
    const payload = await api.get<unknown>(SPECIES_DISPLAY_NAMES_ENDPOINT);
    if (seq !== fetchSeq) return;
    displayNames = toMap(payload);
  } catch (err) {
    if (seq === fetchSeq) {
      logger.debug('speciesDisplayNames: failed to load display names', err);
    }
  }
}

/**
 * The custom display name for a scientific name, or undefined when none is set.
 * Matching is case-insensitive. Reactive: call inside $derived/$effect.
 */
export function getSpeciesDisplayName(scientificName: string | undefined): string | undefined {
  if (!scientificName) return undefined;
  return displayNames.get(scientificName.toLowerCase());
}

/**
 * A stable signature of the display names in a species config map, so a change
 * to anything else (thresholds, intervals, actions) does not trigger a refetch.
 */
export function displayNameSignature(
  config: Record<string, SpeciesConfig> | null | undefined
): string {
  if (config === null || config === undefined || typeof config !== 'object') return '';
  const parts: string[] = [];
  for (const [key, cfg] of Object.entries(config)) {
    const name = typeof cfg.displayName === 'string' ? cfg.displayName.trim() : '';
    if (name !== '') parts.push(`${key.toLowerCase()}\u0000${name}`);
  }
  return parts.sort().join('\u0001');
}

/**
 * Refetch the map whenever the given display-name signature changes. App.svelte
 * passes a store derived from the saved (server-side) settings, which change
 * only once a save has been persisted, so unsaved form edits do not trigger
 * fetches. The first value is skipped: the startup fetch already covers it.
 * Returns the unsubscribe function.
 */
export function refetchOnDisplayNameChange(signatures: Readable<string>): () => void {
  let last: string | undefined;
  return signatures.subscribe(signature => {
    if (last === undefined) {
      last = signature;
      return;
    }
    if (signature === last) return;
    last = signature;
    void loadSpeciesDisplayNames();
  });
}

/** Test helper: reset the store to its initial empty state. */
export function resetSpeciesDisplayNamesForTest(): void {
  displayNames = new Map();
  fetchSeq++;
}
