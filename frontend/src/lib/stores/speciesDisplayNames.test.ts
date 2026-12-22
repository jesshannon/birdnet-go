import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { writable } from 'svelte/store';
import { api } from '$lib/utils/api';
import {
  displayNameSignature,
  getSpeciesDisplayName,
  loadSpeciesDisplayNames,
  refetchOnDisplayNameChange,
  resetSpeciesDisplayNamesForTest,
  SPECIES_DISPLAY_NAMES_ENDPOINT,
} from './speciesDisplayNames.svelte';
import type { SpeciesConfig } from './settings';

vi.mock('$lib/utils/api', () => ({
  api: { get: vi.fn() },
}));

const mockedGet = vi.mocked(api.get);

function config(overrides: Partial<SpeciesConfig> = {}): SpeciesConfig {
  return { threshold: 0.5, interval: 0, actions: [], ...overrides };
}

describe('speciesDisplayNames store', () => {
  beforeEach(() => {
    resetSpeciesDisplayNamesForTest();
    mockedGet.mockReset();
  });

  afterEach(() => {
    resetSpeciesDisplayNamesForTest();
  });

  it('loads the map and looks names up case-insensitively', async () => {
    mockedGet.mockResolvedValueOnce({
      'erithacus rubecula': 'Robin',
      'turdus merula': 'Blackbird',
    });

    await loadSpeciesDisplayNames();

    expect(mockedGet).toHaveBeenCalledWith(SPECIES_DISPLAY_NAMES_ENDPOINT);
    expect(getSpeciesDisplayName('Erithacus rubecula')).toBe('Robin');
    expect(getSpeciesDisplayName('TURDUS MERULA')).toBe('Blackbird');
    expect(getSpeciesDisplayName('Parus major')).toBeUndefined();
    expect(getSpeciesDisplayName(undefined)).toBeUndefined();
    expect(getSpeciesDisplayName('')).toBeUndefined();
  });

  it('ignores malformed entries and payloads', async () => {
    mockedGet.mockResolvedValueOnce({ 'erithacus rubecula': '  ', 'turdus merula': 42 });
    await loadSpeciesDisplayNames();
    expect(getSpeciesDisplayName('Erithacus rubecula')).toBeUndefined();
    expect(getSpeciesDisplayName('Turdus merula')).toBeUndefined();

    mockedGet.mockResolvedValueOnce(['not', 'an', 'object']);
    await loadSpeciesDisplayNames();
    expect(getSpeciesDisplayName('not')).toBeUndefined();
  });

  it('keeps the current map when a fetch fails', async () => {
    mockedGet.mockResolvedValueOnce({ 'erithacus rubecula': 'Robin' });
    await loadSpeciesDisplayNames();

    mockedGet.mockRejectedValueOnce(new Error('401'));
    await loadSpeciesDisplayNames();

    expect(getSpeciesDisplayName('Erithacus rubecula')).toBe('Robin');
  });

  it('discards a superseded fetch', async () => {
    let resolveSlow: (_v: unknown) => void = () => {};
    mockedGet
      .mockImplementationOnce(() => new Promise(resolve => (resolveSlow = resolve)))
      .mockResolvedValueOnce({ 'erithacus rubecula': 'New name' });

    const slow = loadSpeciesDisplayNames();
    await loadSpeciesDisplayNames();
    resolveSlow({ 'erithacus rubecula': 'Old name' });
    await slow;

    expect(getSpeciesDisplayName('Erithacus rubecula')).toBe('New name');
  });

  it('refetches only when the display-name signature changes', async () => {
    mockedGet.mockResolvedValue({});
    const signatures = writable('');
    const unsubscribe = refetchOnDisplayNameChange(signatures);

    expect(mockedGet).not.toHaveBeenCalled(); // first value is covered by the startup fetch

    signatures.set('european robin\u0000Robin');
    expect(mockedGet).toHaveBeenCalledTimes(1);

    signatures.set('european robin\u0000Robin');
    expect(mockedGet).toHaveBeenCalledTimes(1);

    unsubscribe();
    signatures.set('');
    expect(mockedGet).toHaveBeenCalledTimes(1);
  });
});

describe('displayNameSignature', () => {
  it('depends only on keys with a display name and their names', () => {
    const a = displayNameSignature({
      'european robin': config({ displayName: 'Robin' }),
      'great tit': config({ threshold: 0.9 }),
    });
    const b = displayNameSignature({
      'great tit': config({ threshold: 0.1, interval: 30 }),
      'European Robin': config({ displayName: ' Robin ', threshold: 0.7 }),
    });
    expect(a).toBe(b);
    expect(a).not.toBe(
      displayNameSignature({ 'european robin': config({ displayName: 'Robin redbreast' }) })
    );
  });

  it('is empty for a missing or empty config', () => {
    expect(displayNameSignature(undefined)).toBe('');
    expect(displayNameSignature(null)).toBe('');
    expect(displayNameSignature({ 'great tit': config() })).toBe('');
  });
});
