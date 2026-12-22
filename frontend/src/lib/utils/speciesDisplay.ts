import { localizeScientific } from '$lib/stores/speciesDictionary.svelte';
import { getSpeciesDisplayName } from '$lib/stores/speciesDisplayNames.svelte';

/**
 * The species common name to show this visitor, in their UI locale, ignoring
 * any custom display name. Use it where the species' real name matters more
 * than the user's label for it: the settings pages, whose species pickers,
 * lists and config keys work with common and scientific names.
 * Fallback chain: client dictionary (visitor locale) -> server-provided common
 * name (server locale) -> scientific name. Reactive: call inside $derived/$effect.
 */
export function localizeSpeciesCommonName(
  scientificName: string | undefined,
  fallbackCommonName?: string
): string {
  if (scientificName) {
    const localized = localizeScientific(scientificName);
    if (localized) return localized;
  }
  return fallbackCommonName ?? scientificName ?? '';
}

/**
 * The species name to show this visitor: the user's custom display name
 * (realtime.species.config displayName) when one is set, otherwise the common
 * name from localizeSpeciesCommonName. Display only: never send the result back
 * to the API as a species identifier. Reactive: call inside $derived/$effect.
 */
export function localizeSpeciesName(
  scientificName: string | undefined,
  fallbackCommonName?: string
): string {
  return (
    getSpeciesDisplayName(scientificName) ??
    localizeSpeciesCommonName(scientificName, fallbackCommonName)
  );
}
