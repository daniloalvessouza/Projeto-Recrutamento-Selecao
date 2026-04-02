import { describe, expect, it } from 'vitest';

import { api } from './api';

describe('api client', () => {
  it('keeps credentials enabled and has baseURL configured', () => {
    expect(api.defaults.withCredentials).toBe(true);
    expect(api.defaults.baseURL).toBeTruthy();
  });
});
